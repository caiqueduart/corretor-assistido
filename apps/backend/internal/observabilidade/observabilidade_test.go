package observabilidade

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExpoeMetricasDosGoldenSignals(t *testing.T) {
	m := Nova(func() float64 { return 2 }, 4)
	m.Requisicao("GET", "GET /api/textos/{id}", 200, 30*time.Millisecond)
	m.Requisicao("POST", "", 500, time.Second)
	m.Correcao("gemini-teste", true, 2*time.Second)

	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	corpo, _ := io.ReadAll(rec.Body)
	texto := string(corpo)

	for _, esperado := range []string{
		`corretor_http_requisicoes_total{metodo="GET",rota="GET /api/textos/{id}",status="200"} 1`,
		`corretor_http_requisicoes_total{metodo="POST",rota="sem_rota",status="500"} 1`,
		`corretor_http_duracao_segundos_bucket{metodo="GET",rota="GET /api/textos/{id}",le="0.05"} 1`,
		`corretor_correcoes_total{modelo="gemini-teste",resultado="ok"} 1`,
		`corretor_correcoes_em_andamento 2`,
		`corretor_correcoes_capacidade 4`,
		`go_goroutines`,
	} {
		if !strings.Contains(texto, esperado) {
			t.Errorf("métrica ausente: %s", esperado)
		}
	}
}
