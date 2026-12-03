// Package observabilidade expõe as métricas do servidor no formato do Prometheus.
//
// As métricas seguem os quatro Golden Signals do Google (livro de SRE):
//   - Tráfego:    corretor_http_requisicoes_total (taxa de requisições por rota)
//   - Erros:      corretor_http_requisicoes_total com status 5xx
//   - Latência:   corretor_http_duracao_segundos (histograma por rota)
//   - Saturação:  corretor_correcoes_em_andamento / corretor_correcoes_capacidade
//
// A correção por IA é a operação mais lenta e cara do sistema, por isso tem
// contador e histograma próprios (corretor_correcoes_total e
// corretor_correcao_duracao_segundos).
package observabilidade

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metricas guarda os coletores. Cada servidor tem o seu registro, o que
// permite criar vários servidores nos testes sem conflito de registro.
type Metricas struct {
	reg        *prometheus.Registry
	requisicao *prometheus.CounterVec
	duracao    *prometheus.HistogramVec
	correcoes  *prometheus.CounterVec
	correcao   *prometheus.HistogramVec
}

// Nova cria as métricas. emAndamento informa quantas correções estão ocupando
// a fila no momento e capacidade é o limite de correções simultâneas.
func Nova(emAndamento func() float64, capacidade int) *Metricas {
	m := &Metricas{
		reg: prometheus.NewRegistry(),
		requisicao: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "corretor_http_requisicoes_total",
			Help: "Requisições HTTP atendidas, por método, rota e status.",
		}, []string{"metodo", "rota", "status"}),
		duracao: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "corretor_http_duracao_segundos",
			Help:    "Tempo de resposta das requisições HTTP, por método e rota.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30},
		}, []string{"metodo", "rota"}),
		correcoes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "corretor_correcoes_total",
			Help: "Correções executadas, por modelo de IA e resultado (ok ou erro).",
		}, []string{"modelo", "resultado"}),
		correcao: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "corretor_correcao_duracao_segundos",
			Help:    "Tempo de uma correção completa (apontamentos e notas), por modelo de IA.",
			Buckets: []float64{0.1, 0.5, 1, 2.5, 5, 10, 20, 30, 60, 90, 150},
		}, []string{"modelo"}),
	}
	m.reg.MustRegister(
		m.requisicao, m.duracao, m.correcoes, m.correcao,
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "corretor_correcoes_em_andamento",
			Help: "Correções ocupando a fila neste momento (saturação).",
		}, emAndamento),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "corretor_correcoes_capacidade",
			Help: "Máximo de correções simultâneas (CORRECAO_CONCORRENCIA).",
		}, func() float64 { return float64(capacidade) }),
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	return m
}

// Handler responde em /metrics, no formato lido pelo Prometheus.
func (m *Metricas) Handler() http.Handler {
	return promhttp.HandlerFor(m.reg, promhttp.HandlerOpts{Registry: m.reg})
}

// Requisicao registra uma requisição atendida. rota é o padrão do roteador
// (ex.: "GET /api/textos/{id}"), nunca o caminho com ids, para manter poucas séries.
func (m *Metricas) Requisicao(metodo, rota string, status int, d time.Duration) {
	if rota == "" {
		rota = "sem_rota"
	}
	m.requisicao.WithLabelValues(metodo, rota, strconv.Itoa(status)).Inc()
	m.duracao.WithLabelValues(metodo, rota).Observe(d.Seconds())
}

// Correcao registra o fim de uma correção.
func (m *Metricas) Correcao(modelo string, ok bool, d time.Duration) {
	resultado := "ok"
	if !ok {
		resultado = "erro"
	}
	m.correcoes.WithLabelValues(modelo, resultado).Inc()
	m.correcao.WithLabelValues(modelo).Observe(d.Seconds())
}
