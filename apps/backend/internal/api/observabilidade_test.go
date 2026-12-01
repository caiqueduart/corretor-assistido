package api

import (
	"strings"
	"testing"
)

// O /metrics é lido pelo Prometheus e usa a rota do roteador como rótulo,
// nunca o caminho com o id, para não criar uma série por texto.
func TestExpoeMetricasParaOPrometheus(t *testing.T) {
	c, _ := novoAmbiente(t, nil)
	exigir(t, c.chamar("GET", "/healthz", "", nil), 200, "saúde")
	exigir(t, c.chamar("GET", "/api/textos/abc", "", nil), 401, "sem login")

	r := c.chamar("GET", "/metrics", "", nil)
	exigir(t, r, 200, "métricas")
	texto := string(r.bruto)
	for _, esperado := range []string{
		`corretor_http_requisicoes_total{metodo="GET",rota="GET /healthz",status="200"} 1`,
		`corretor_http_requisicoes_total{metodo="GET",rota="GET /api/textos/{id}",status="401"} 1`,
		`corretor_correcoes_capacidade 2`,
	} {
		if !strings.Contains(texto, esperado) {
			t.Errorf("métrica ausente: %s", esperado)
		}
	}
}
