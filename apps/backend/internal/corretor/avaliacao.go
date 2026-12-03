package corretor

import (
	"fmt"
	"strings"

	"corretor-textual/internal/dominio"
	"corretor-textual/internal/ia"
)

// NotaBruta é a nota de um item (competência ou critério) como a IA a devolve.
type NotaBruta struct {
	Chave         string `json:"chave"`
	Nota          int    `json:"nota"`
	Justificativa string `json:"justificativa"`
	Melhorar      string `json:"melhorar"`
	Sugestao      string `json:"sugestao"`
}

// NormalizarNotas exige todos os itens e leva cada nota à escala da modalidade
// (no ENEM, ao nível oficial mais próximo).
func NormalizarNotas(modalidade string, itens []dominio.ItemAvaliacao, brutas []NotaBruta, pesos map[string]int) ([]dominio.Nota, error) {
	por := map[string]NotaBruta{}
	for _, b := range brutas {
		por[strings.ToLower(strings.TrimSpace(b.Chave))] = b
	}
	maxima := dominio.NotaMaxima(modalidade)
	out := make([]dominio.Nota, 0, len(itens))
	for _, it := range itens {
		b, ok := por[it.Chave]
		if !ok {
			return nil, fmt.Errorf("%w: faltou a nota de %s", ia.ErrFormato, it.Titulo)
		}
		nota := min(max(b.Nota, 0), maxima)
		if modalidade == dominio.ModalidadeEnem {
			nota = (nota + 20) / 40 * 40
		}
		peso := 1
		if modalidade == dominio.ModalidadeConvencional && pesos[it.Chave] > 0 {
			peso = pesos[it.Chave]
		}
		out = append(out, dominio.Nota{
			Chave: it.Chave, Titulo: it.Titulo, Peso: peso, NotaMaxima: maxima, NotaIA: nota,
			Justificativa: strings.TrimSpace(b.Justificativa), Melhorar: strings.TrimSpace(b.Melhorar), Sugestao: strings.TrimSpace(b.Sugestao),
		})
	}
	return out, nil
}
