package ia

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
)

var pedidoTeste = Pedido{
	Nome:    "teste",
	Sistema: "Instruções.",
	Usuario: "<texto_do_estudante>Texto.</texto_do_estudante>",
	Esquema: map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"ok": map[string]any{"type": "boolean"}},
		"required":             []string{"ok"},
		"additionalProperties": false,
	},
}

func respostaChatJSON(conteudo, fim string) string {
	b, _ := json.Marshal(map[string]any{
		"choices": []any{map[string]any{
			"message":       map[string]any{"role": "assistant", "content": conteudo},
			"finish_reason": fim,
		}},
	})
	return string(b)
}

func TestMontaPedidoELeResposta(t *testing.T) {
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
		// resposta com cerca de código, como alguns modelos devolvem
		_, _ = io.WriteString(w, respostaChatJSON("```json\n{\"ok\":true}\n```", "stop"))
	}))
	defer srv.Close()

	c := &ChatCompativel{APIKey: "chave-teste", NomeModelo: "gemini-teste", BaseURL: srv.URL, HTTP: srv.Client()}
	var out struct{ Ok bool }
	if err := c.GerarJSON(context.Background(), pedidoTeste, &out); err != nil {
		t.Fatal(err)
	}
	if !out.Ok {
		t.Fatal("resposta não decodificada")
	}
	if pedido["model"] != "gemini-teste" {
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
	if sis := msgs[0].(map[string]any)["content"].(string); !strings.Contains(sis, "JSON Schema") {
		t.Error("instruções sem o esquema JSON")
	}
	if usu := msgs[1].(map[string]any)["content"].(string); usu != pedidoTeste.Usuario {
		t.Errorf("mensagem do usuário = %q", usu)
	}
}

func TestErros(t *testing.T) {
	casos := []struct {
		nome     string
		status   int
		corpo    string
		esperado error
		chamadas int32
	}{
		{"limite", 429, `{"error":{"message":"Rate limit reached","type":"tokens"}}`, ErrLimite, 2},
		// cota do dia esgotada: não adianta repetir
		{"cota diaria", 429, `[{"error":{"code":429,"message":"Quota exceeded: Generate content requests per day limit exceeded on Free Tier."}}]`, ErrCotaDiaria, 1},
		{"indisponivel", 503, `{"error":{"message":"over capacity"}}`, ErrIndisponivel, 2},
		{"esquema", 400, `{"error":{"message":"Generated JSON does not match the expected schema.","code":"json_validate_failed"}}`, ErrFormato, 2},
		{"chave", 401, `{"error":{"message":"Invalid API Key"}}`, ErrConfiguracao, 1},
		// 400 genérico: tenta uma vez com o esquema e outra só com JSON
		{"gemini", 400, `[{"error":{"code":400,"message":"API key not valid","status":"INVALID_ARGUMENT"}}]`, ErrConfiguracao, 2},
		{"longo", 400, `{"error":{"message":"maximum context length exceeded"}}`, ErrTextoMuitoLong, 1},
		{"recusa", 200, respostaChatJSON("{}", "content_filter"), ErrRecusa, 1},
		{"cortada", 200, respostaChatJSON(`{"o`, "length"), ErrFormato, 1},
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
			c := &ChatCompativel{APIKey: "k", NomeModelo: "m", BaseURL: srv.URL, HTTP: srv.Client(), Tentativas: 2}
			var out map[string]any
			err := c.GerarJSON(context.Background(), pedidoTeste, &out)
			if !errors.Is(err, tc.esperado) {
				t.Fatalf("erro = %v, esperado %v", err, tc.esperado)
			}
			if got := n.Load(); got != tc.chamadas {
				t.Errorf("chamadas = %d, esperado %d", got, tc.chamadas)
			}
		})
	}
}

func TestSemEsquemaQuandoServicoRecusa(t *testing.T) {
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
		_, _ = io.WriteString(w, respostaChatJSON(`{"ok":true}`, "stop"))
	}))
	defer srv.Close()
	c := &ChatCompativel{APIKey: "k", NomeModelo: "m", BaseURL: srv.URL, HTTP: srv.Client()}
	for i := 0; i < 2; i++ {
		var out map[string]any
		if err := c.GerarJSON(context.Background(), pedidoTeste, &out); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(formatos, ",") != "json_schema,json_object,json_object" {
		t.Fatalf("formatos = %v", formatos)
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
