// Package corretor gera a correção de um texto com a IA: os apontamentos de
// cada desvio e as notas sugeridas, numa chamada só. A IA em si fica atrás do adaptador ia.Provedor.
package corretor

import (
	"context"
	"errors"
	"sort"
	"strings"

	"corretor-textual/internal/dominio"
	"corretor-textual/internal/ia"
)

// MaxCaracteres limita o tamanho de um texto enviado à correção.
const MaxCaracteres = 20000

// Corretor corrige e avalia textos usando um provedor de IA.
type Corretor struct {
	IA ia.Provedor
}

// Bruto é um apontamento como a IA o devolve, antes de ser localizado no texto.
type Bruto struct {
	Trecho     string `json:"trecho"`
	Sugestao   string `json:"sugestao"`
	Criterio   string `json:"criterio"`
	Explicacao string `json:"explicacao"`
	Variacao   bool   `json:"variacao"`
}

// Resposta é a saída da IA na correção.
type Resposta struct {
	Apontamentos    []Bruto     `json:"apontamentos"`
	ComentarioGeral string      `json:"comentario_geral"`
	Notas           []NotaBruta `json:"notas,omitempty"`
}

// Resultado é a correção pronta para gravar.
type Resultado struct {
	Criterios    []string
	Apontamentos []dominio.Apontamento
	Comentario   string
	Descartados  int
	Notas        []dominio.Nota // sugestões: o professor valida cada uma
}

// Corrigir pede à IA, numa chamada só, os apontamentos, o comentário e as notas
// do texto; localiza cada apontamento e leva as notas à escala da modalidade.
func (c *Corretor) Corrigir(ctx context.Context, p Pedido, pesos map[string]int) (Resultado, error) {
	if len([]rune(p.Texto)) > MaxCaracteres {
		return Resultado{}, ia.ErrTextoMuitoLong
	}
	sistema, usuario := MontarPedido(p)
	var resp Resposta
	if err := c.IA.GerarJSON(ctx, ia.Pedido{Nome: "correcao", Sistema: sistema, Usuario: usuario, Esquema: esquema(p)}, &resp); err != nil {
		return Resultado{}, err
	}
	var notas []dominio.Nota
	if len(p.Itens) > 0 {
		var err error
		if notas, err = NormalizarNotas(p.Modalidade, p.Itens, resp.Notas, pesos); err != nil {
			return Resultado{}, err
		}
	}
	aps, desc := Localizar(p.Texto, resp.Apontamentos, p.Criterios)
	return Resultado{
		Criterios:    append([]string(nil), p.Criterios...),
		Apontamentos: aps,
		Comentario:   strings.TrimSpace(resp.ComentarioGeral),
		Descartados:  desc,
		Notas:        notas,
	}, nil
}

type faixa struct{ ini, fim int }

func sobrepoe(fs []faixa, ini, fim int) bool {
	for _, f := range fs {
		if ini < f.fim && f.ini < fim {
			return true
		}
	}
	return false
}

// Localizar encontra cada trecho no texto e devolve os apontamentos em ordem,
// sem sobreposição, com posições em unidades UTF-16. Apontamentos que não
// correspondem a um trecho do texto, que não mudam nada ou que fogem dos
// critérios ativos são descartados.
func Localizar(texto string, brutos []Bruto, criterios []string) ([]dominio.Apontamento, int) {
	canon := map[string]string{}
	for _, c := range criterios {
		canon[strings.ToLower(c)] = c
	}
	type achado struct {
		b        Bruto
		ini, fim int
		criterio string
	}
	var achados []achado
	var ocupadas []faixa
	descartados := 0
	cursor := 0
	for _, b := range brutos {
		crit, ok := canon[strings.ToLower(strings.TrimSpace(b.Criterio))]
		if b.Trecho == "" || b.Trecho == b.Sugestao || !ok {
			descartados++
			continue
		}
		ini := -1
		if i := strings.Index(texto[cursor:], b.Trecho); i >= 0 {
			ini = cursor + i
		}
		if ini >= 0 && sobrepoe(ocupadas, ini, ini+len(b.Trecho)) {
			ini = -1
		}
		if ini < 0 {
			// Procura do início uma ocorrência livre.
			for de := 0; de <= len(texto); {
				i := strings.Index(texto[de:], b.Trecho)
				if i < 0 {
					break
				}
				c := de + i
				if !sobrepoe(ocupadas, c, c+len(b.Trecho)) {
					ini = c
					break
				}
				de = c + 1
			}
		}
		if ini < 0 {
			descartados++
			continue
		}
		fim := ini + len(b.Trecho)
		ocupadas = append(ocupadas, faixa{ini, fim})
		achados = append(achados, achado{b, ini, fim, crit})
		cursor = fim
	}
	sort.SliceStable(achados, func(i, j int) bool { return achados[i].ini < achados[j].ini })
	out := make([]dominio.Apontamento, 0, len(achados))
	for i, a := range achados {
		ini16 := dominio.TamanhoUTF16(texto[:a.ini])
		out = append(out, dominio.Apontamento{
			Ordem:      i,
			Criterio:   a.criterio,
			Trecho:     a.b.Trecho,
			Inicio:     ini16,
			Fim:        ini16 + dominio.TamanhoUTF16(a.b.Trecho),
			Sugestao:   a.b.Sugestao,
			Explicacao: strings.TrimSpace(a.b.Explicacao),
			Variacao:   a.b.Variacao,
		})
	}
	return out, descartados
}

// MensagemProfessor traduz um erro de correção para o professor.
func MensagemProfessor(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "A correção demorou demais e foi interrompida. Tente de novo."
	case errors.Is(err, context.Canceled):
		return "A correção foi interrompida. Tente de novo."
	case errors.Is(err, ia.ErrTextoMuitoLong):
		return "O texto é longo demais para uma correção. Divida em partes."
	case errors.Is(err, ia.ErrRecusa):
		return "A IA recusou este texto. Corrija manualmente."
	case errors.Is(err, ia.ErrFormato):
		return "A IA respondeu fora do formato esperado. Tente de novo."
	case errors.Is(err, ia.ErrCotaDiaria):
		return "A cota diária gratuita da IA acabou. Ela volta em algumas horas (por volta das 5h)."
	case errors.Is(err, ia.ErrLimite):
		return "Muitas correções seguidas. Aguarde um minuto e tente de novo."
	case errors.Is(err, ia.ErrIndisponivel):
		return "A IA está indisponível no momento. Tente de novo em instantes."
	case errors.Is(err, ia.ErrConfiguracao):
		return "A IA não aceitou o pedido. Verifique a chave e o modelo configurados no servidor."
	}
	return "A correção falhou. Tente de novo em instantes."
}
