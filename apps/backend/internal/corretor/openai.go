package corretor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

// Compativel é o motor de correção que fala o formato de chat da OpenAI
// (POST {BaseURL}/chat/completions), aceito pela maioria dos provedores:
// Google Gemini (padrão, plano gratuito), Groq, OpenRouter e Ollama.
// Trocar de provedor é só mudar BaseURL, Modelo e APIKey.
//
// Como na Claude API, só o texto, o tema e os critérios vão ao provedor:
// matrícula, turma e perfil do estudante nunca saem do servidor.
type Compativel struct {
	APIKey     string
	Modelo     string
	BaseURL    string // ex.: https://generativelanguage.googleapis.com/v1beta/openai
	MaxTokens  int
	HTTP       *http.Client
	Tentativas int // tentativas em erros temporários (padrão 3)

	// semEsquema fica ligado quando o provedor recusou o JSON Schema em response_format;
	// a partir daí o pedido usa {"type":"json_object"} e o esquema segue só nas instruções.
	semEsquema atomic.Bool
}

// errPedidoInvalido marca um HTTP 400 que não se encaixa nos outros casos.
var errPedidoInvalido = errors.New("pedido recusado pelo provedor")

func (c *Compativel) Nome() string { return "ia" }

func (c *Compativel) Corrigir(ctx context.Context, texto string, criterios []string) (Resposta, error) {
	sistema, usuario := MontarPedido(texto, criterios)
	var out Resposta
	return out, c.chamar(ctx, "correcao", sistema, usuario, esquema(criterios), &out)
}

func (c *Compativel) Avaliar(ctx context.Context, p PedidoAvaliacao) ([]NotaBruta, error) {
	sistema, usuario := MontarPedidoAvaliacao(p)
	var out struct {
		Notas []NotaBruta `json:"notas"`
	}
	if err := c.chamar(ctx, "avaliacao", sistema, usuario, esquemaAvaliacao(p), &out); err != nil {
		return nil, err
	}
	return out.Notas, nil
}

type pedidoChat struct {
	Model          string         `json:"model"`
	Messages       []mensagemAPI  `json:"messages"`
	MaxTokens      int            `json:"max_tokens"`
	Temperature    float64        `json:"temperature"`
	ResponseFormat map[string]any `json:"response_format"`
}

type respostaChat struct {
	Choices []struct {
		Message struct {
			Content *string `json:"content"`
			Refusal *string `json:"refusal"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

type erroChat struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    any    `json:"code"`
	} `json:"error"`
}

func (c *Compativel) chamar(ctx context.Context, nome, sistema, usuario string, schema map[string]any, destino any) error {
	maxTok := c.MaxTokens
	if maxTok <= 0 {
		maxTok = 8000
	}
	// O esquema vai também nas instruções: assim provedores que ignoram response_format
	// ainda recebem o formato esperado.
	esq, err := json.Marshal(schema)
	if err != nil {
		return err
	}
	sistema += "\n\nResponda SOMENTE com um objeto JSON válido que siga este JSON Schema, sem texto antes ou depois:\n" + string(esq)
	montar := func(formato map[string]any) ([]byte, error) {
		return json.Marshal(pedidoChat{
			Model: c.Modelo,
			Messages: []mensagemAPI{
				{Role: "system", Content: sistema},
				{Role: "user", Content: usuario},
			},
			MaxTokens:      maxTok,
			Temperature:    0.2,
			ResponseFormat: formato,
		})
	}
	tentar := func(formato map[string]any) error {
		corpo, err := montar(formato)
		if err != nil {
			return err
		}
		return repetir(ctx, c.Tentativas, func() (string, time.Duration, error) { return c.enviar(ctx, corpo) }, destino)
	}
	modoJSON := map[string]any{"type": "json_object"}
	if c.semEsquema.Load() {
		return tentar(modoJSON)
	}
	err = tentar(map[string]any{
		"type":        "json_schema",
		"json_schema": map[string]any{"name": nome, "schema": schema},
	})
	if !errors.Is(err, errPedidoInvalido) {
		return err
	}
	// Alguns provedores (ex.: a camada OpenAI do Gemini) não aceitam todo o JSON Schema.
	// Tenta de novo pedindo só JSON; se der certo, segue assim.
	if tentar(modoJSON) != nil {
		return err
	}
	c.semEsquema.Store(true)
	return nil
}

// enviar faz uma chamada e devolve o JSON da resposta (mesma convenção de espera de Anthropic.enviar).
func (c *Compativel) enviar(ctx context.Context, corpo []byte) (string, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(corpo))
	if err != nil {
		return "", -1, err
	}
	req.Header.Set("content-type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("authorization", "Bearer "+c.APIKey)
	}
	cli := c.HTTP
	if cli == nil {
		cli = http.DefaultClient
	}
	res, err := cli.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", -1, ctx.Err()
		}
		return "", 0, fmt.Errorf("%w: %v", ErrIndisponivel, err)
	}
	defer res.Body.Close()
	dados, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return "", 0, fmt.Errorf("%w: %v", ErrIndisponivel, err)
	}
	if res.StatusCode != http.StatusOK {
		msg := mensagemErroChat(res.StatusCode, dados)
		baixa := strings.ToLower(msg)
		switch {
		case res.StatusCode == http.StatusTooManyRequests:
			return "", retryAfter(res.Header.Get("retry-after")), fmt.Errorf("%w (%s)", ErrLimite, msg)
		case res.StatusCode >= 500:
			return "", retryAfter(res.Header.Get("retry-after")), fmt.Errorf("%w (%s)", ErrIndisponivel, msg)
		case res.StatusCode == http.StatusBadRequest && (strings.Contains(baixa, "json_validate_failed") || strings.Contains(baixa, "does not match the expected schema") || strings.Contains(baixa, "failed to generate json")):
			// o modelo gerou JSON fora do esquema: vale tentar de novo
			return "", 0, fmt.Errorf("%w (%s)", ErrFormato, msg)
		case res.StatusCode == http.StatusBadRequest && (strings.Contains(baixa, "context_length") || strings.Contains(baixa, "too long") || strings.Contains(baixa, "maximum context")):
			return "", -1, fmt.Errorf("%w (%s)", ErrTextoMuitoLong, msg)
		case res.StatusCode == http.StatusBadRequest:
			return "", -1, fmt.Errorf("%w: %w (%s)", ErrConfiguracao, errPedidoInvalido, msg)
		default:
			return "", -1, fmt.Errorf("%w (%s)", ErrConfiguracao, msg)
		}
	}
	var r respostaChat
	if err := json.Unmarshal(dados, &r); err != nil {
		return "", -1, fmt.Errorf("%w: %v", ErrFormato, err)
	}
	if len(r.Choices) == 0 {
		return "", -1, fmt.Errorf("%w: resposta sem escolhas", ErrFormato)
	}
	ch := r.Choices[0]
	if ch.Message.Refusal != nil && strings.TrimSpace(*ch.Message.Refusal) != "" {
		return "", -1, ErrRecusa
	}
	switch ch.FinishReason {
	case "content_filter":
		return "", -1, ErrRecusa
	case "length":
		return "", -1, fmt.Errorf("%w: resposta cortada pelo limite de tokens", ErrFormato)
	}
	if ch.Message.Content == nil {
		return "", -1, fmt.Errorf("%w: resposta sem texto", ErrFormato)
	}
	return extrairJSON(*ch.Message.Content), -1, nil
}

// mensagemErroChat resume o corpo de erro (alguns provedores, como o Gemini, mandam uma lista).
func mensagemErroChat(status int, dados []byte) string {
	var e erroChat
	if json.Unmarshal(dados, &e) != nil || e.Error.Message == "" {
		var lista []erroChat
		if json.Unmarshal(dados, &lista) == nil && len(lista) > 0 {
			e = lista[0]
		}
	}
	codigo := ""
	if e.Error.Code != nil {
		codigo = fmt.Sprint(e.Error.Code)
	}
	if e.Error.Message == "" {
		t := strings.TrimSpace(string(dados))
		if len(t) > 300 {
			t = t[:300]
		}
		return fmt.Sprintf("HTTP %d: %s", status, t)
	}
	return fmt.Sprintf("HTTP %d %s %s: %s", status, e.Error.Type, codigo, e.Error.Message)
}

// extrairJSON tira cercas de código (```json ... ```) e texto em volta do objeto JSON,
// comuns em modelos abertos mesmo com response_format.
func extrairJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
		s = strings.TrimSpace(s)
	}
	if !strings.HasPrefix(s, "{") {
		if i, j := strings.Index(s, "{"), strings.LastIndex(s, "}"); i >= 0 && j > i {
			s = s[i : j+1]
		}
	}
	return s
}
