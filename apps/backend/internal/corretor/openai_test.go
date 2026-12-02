package corretor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"corretor-textual/internal/dominio"
)

func respostaChatJSON(conteudo, fim string) string {
	b, _ := json.Marshal(map[string]any{
		"choices": []any{map[string]any{
			"message":       map[string]any{"role": "assistant", "content": conteudo},
			"finish_reason": fim,
		}},
	})
	return string(b)
}

func TestCompativelMontaPedidoELeResposta(t *testing.T) {
	var pedido map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("caminho = %s", r.URL.Path)
		}
		if got := r.Header.Get("authorization"); got != "Bearer chave-teste" {
			t.Errorf("authorization = %q", got)
		}
		corpo, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(corpo, &pedido)
		// resposta com cerca de código, como alguns modelos abertos devolvem
		conteudo := "```json\n{\"apontamentos\":[{\"trecho\":\"nós vai\",\"sugestao\":\"nós vamos\",\"criterio\":\"concordância\",\"explicacao\":\"x\",\"variacao\":true}],\"comentario_geral\":\"Bom texto.\"}\n```"
		_, _ = io.WriteString(w, respostaChatJSON(conteudo, "stop"))
	}))
	defer srv.Close()

	c := &Compativel{APIKey: "chave-teste", Modelo: "openai/gpt-oss-120b", BaseURL: srv.URL, HTTP: srv.Client()}
	res, err := Executar(context.Background(), c, "Amanhã nós vai na feira.", []string{"concordância"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Apontamentos) != 1 || res.Apontamentos[0].Sugestao != "nós vamos" || res.Comentario != "Bom texto." {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	if pedido["model"] != "openai/gpt-oss-120b" {
		t.Errorf("model = %v", pedido["model"])
	}
	rf, _ := pedido["response_format"].(map[string]any)
	if rf["type"] != "json_schema" {
		t.Errorf("response_format = %v", rf)
	}
	msgs, _ := pedido["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("mensagens = %d", len(msgs))
	}
	sis := msgs[0].(map[string]any)["content"].(string)
	if !strings.Contains(sis, "JSON Schema") {
		t.Error("instruções sem o esquema JSON")
	}
}

func TestCompativelAvalia(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, respostaChatJSON(`{"notas":[{"chave":"c1","nota":7,"justificativa":"j","melhorar":"m","sugestao":"s"}]}`, "stop"))
	}))
	defer srv.Close()
	c := &Compativel{Modelo: "m", BaseURL: srv.URL, HTTP: srv.Client()}
	notas, err := c.Avaliar(context.Background(), PedidoAvaliacao{
		Modalidade: dominio.ModalidadeConvencional, Texto: "Texto.",
		Itens: []dominio.ItemAvaliacao{{Chave: "c1", Titulo: "Item"}},
	})
	if err != nil || len(notas) != 1 || notas[0].Nota != 7 {
		t.Fatalf("notas = %+v, err = %v", notas, err)
	}
}

func TestCompativelErros(t *testing.T) {
	casos := []struct {
		nome     string
		status   int
		corpo    string
		esperado error
		chamadas int32
	}{
		{"limite", 429, `{"error":{"message":"Rate limit reached","type":"tokens"}}`, ErrLimite, 2},
		{"indisponivel", 503, `{"error":{"message":"over capacity"}}`, ErrIndisponivel, 2},
		{"esquema", 400, `{"error":{"message":"Generated JSON does not match the expected schema.","code":"json_validate_failed"}}`, ErrFormato, 2},
		{"chave", 401, `{"error":{"message":"Invalid API Key"}}`, ErrConfiguracao, 1},
		{"gemini", 400, `[{"error":{"code":400,"message":"API key not valid","status":"INVALID_ARGUMENT"}}]`, ErrConfiguracao, 2},
		{"recusa", 200, respostaChatJSON("{}", "content_filter"), ErrRecusa, 1},
		{"cortada", 200, respostaChatJSON(`{"apont`, "length"), ErrFormato, 1},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			var n atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n.Add(1)
				w.Header().Set("retry-after", "0")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.corpo)
			}))
			defer srv.Close()
			c := &Compativel{APIKey: "k", Modelo: "m", BaseURL: srv.URL, HTTP: srv.Client(), Tentativas: 2}
			_, err := c.Corrigir(context.Background(), "texto", []string{"ortografia"})
			if !errors.Is(err, tc.esperado) {
				t.Fatalf("erro = %v, esperado %v", err, tc.esperado)
			}
			if got := n.Load(); got != tc.chamadas {
				t.Errorf("chamadas = %d, esperado %d", got, tc.chamadas)
			}
		})
	}
}

func TestExtrairJSON(t *testing.T) {
	for entrada, saida := range map[string]string{
		`{"a":1}`:                        `{"a":1}`,
		"```json\n{\"a\":1}\n```":        `{"a":1}`,
		"Aqui está:\n{\"a\":1}\nPronto.": `{"a":1}`,
	} {
		if got := extrairJSON(entrada); got != saida {
			t.Errorf("extrairJSON(%q) = %q", entrada, got)
		}
	}
}

func TestCompativelSemEsquemaQuandoProvedorRecusa(t *testing.T) {
	var formatos []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			ResponseFormat struct {
				Type string `json:"type"`
			} `json:"response_format"`
		}
		corpo, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(corpo, &p)
		formatos = append(formatos, p.ResponseFormat.Type)
		if p.ResponseFormat.Type == "json_schema" {
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `[{"error":{"code":400,"message":"Invalid JSON payload received.","status":"INVALID_ARGUMENT"}}]`)
			return
		}
		_, _ = io.WriteString(w, respostaChatJSON(`{"apontamentos":[],"comentario_geral":"Ok."}`, "stop"))
	}))
	defer srv.Close()
	c := &Compativel{APIKey: "k", Modelo: "gemini-3.5-flash", BaseURL: srv.URL, HTTP: srv.Client()}
	for i := 0; i < 2; i++ {
		if _, err := c.Corrigir(context.Background(), "texto", []string{"ortografia"}); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(formatos, ",") != "json_schema,json_object,json_object" {
		t.Fatalf("formatos = %v", formatos)
	}
}
