package corretor

// Montagem do pedido enviado à IA: a mensagem com o texto e o formato da
// resposta (JSON Schema). As instruções (o tom e as regras da correção) ficam
// em instrucoes/*.md, carregadas por instrucoes.go. Só o texto, o tema e os
// critérios entram no pedido: matrícula e perfil do estudante nunca
// saem do servidor.

import (
	"fmt"
	"strings"

	"corretor-textual/internal/dominio"
)

// Pedido reúne o que a IA recebe numa correção. Só o texto, o tema, os critérios e
// os itens de nota: matrícula e perfil do estudante nunca saem do servidor.
type Pedido struct {
	Modalidade string
	Texto      string
	Tema       string
	Criterios  []string                // critérios ativos dos apontamentos
	Itens      []dominio.ItemAvaliacao // competências (ENEM) ou critérios (convencional) que recebem nota
}

// MontarPedido devolve as instruções e a mensagem enviadas ao modelo: apontamentos,
// comentário e notas vão num pedido só, para gastar uma chamada por correção.
func MontarPedido(p Pedido) (sistema, usuario string) {
	var b strings.Builder
	fmt.Fprintf(&b, "Critérios ativos para os apontamentos: %s.\n\n", strings.Join(p.Criterios, ", "))
	if len(p.Itens) > 0 {
		if p.Modalidade == dominio.ModalidadeEnem {
			b.WriteString("Modalidade: redação do ENEM (texto dissertativo-argumentativo). Avalie com a régua oficial do ENEM, nota 0, 40, 80, 120, 160 ou 200 em cada competência.\n")
			fmt.Fprintf(&b, "O texto ocupa cerca de %d linhas da folha de redação (o modelo pede de %d a %d).\n", dominio.ContarLinhas(p.Texto), dominio.LinhasMinimasEnem, dominio.LinhasMaximasEnem)
		} else {
			b.WriteString("Modalidade: correção convencional. Dê uma nota inteira de 0 a 10 em cada critério.\n")
		}
		if p.Tema != "" {
			fmt.Fprintf(&b, "Tema da proposta: %s\n", p.Tema)
		}
		b.WriteString("\nItens para as notas:\n")
		for _, it := range p.Itens {
			fmt.Fprintf(&b, "- %s: %s. %s\n", it.Chave, it.Titulo, it.Descricao)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "<texto_do_estudante>\n%s\n</texto_do_estudante>", p.Texto)
	sistema = instrucoesCorrecao
	if len(p.Itens) > 0 {
		sistema += "\n\n" + instrucoesAvaliacao
	}
	return sistema, b.String()
}

// esquema é o formato da resposta: apontamentos, comentário geral e, se houver itens, as notas.
func esquema(p Pedido) map[string]any {
	props := map[string]any{
		"apontamentos": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"trecho":     map[string]any{"type": "string"},
					"sugestao":   map[string]any{"type": "string"},
					"criterio":   map[string]any{"type": "string", "enum": p.Criterios},
					"explicacao": map[string]any{"type": "string"},
					"variacao":   map[string]any{"type": "boolean"},
				},
				"required":             []string{"trecho", "sugestao", "criterio", "explicacao", "variacao"},
				"additionalProperties": false,
			},
		},
		"comentario_geral": map[string]any{"type": "string"},
	}
	obrigatorios := []string{"apontamentos", "comentario_geral"}
	if len(p.Itens) > 0 {
		chaves := make([]string, len(p.Itens))
		for i, it := range p.Itens {
			chaves[i] = it.Chave
		}
		nota := map[string]any{"type": "integer", "minimum": 0, "maximum": dominio.NotaMaxima(p.Modalidade)}
		if p.Modalidade == dominio.ModalidadeEnem {
			nota = map[string]any{"type": "integer", "enum": []int{0, 40, 80, 120, 160, 200}}
		}
		props["notas"] = map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"chave":         map[string]any{"type": "string", "enum": chaves},
					"nota":          nota,
					"justificativa": map[string]any{"type": "string"},
					"melhorar":      map[string]any{"type": "string"},
					"sugestao":      map[string]any{"type": "string"},
				},
				"required":             []string{"chave", "nota", "justificativa", "melhorar", "sugestao"},
				"additionalProperties": false,
			},
		}
		obrigatorios = append(obrigatorios, "notas")
	}
	return map[string]any{
		"type":                 "object",
		"properties":           props,
		"required":             obrigatorios,
		"additionalProperties": false,
	}
}
