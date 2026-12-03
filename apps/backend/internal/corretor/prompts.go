package corretor

// Montagem dos pedidos enviados à IA: a mensagem com o texto e o formato da
// resposta (JSON Schema). As instruções (o tom e as regras da correção) ficam
// em instrucoes/*.md, carregadas por instrucoes.go. Só o texto, o tema e os
// critérios entram nos pedidos: matrícula, turma e perfil do estudante nunca
// saem do servidor.

import (
	"fmt"
	"strings"

	"corretor-textual/internal/dominio"
)

// ---------- correção (apontamentos) ----------

// MontarPedido devolve as instruções e a mensagem enviadas ao modelo.
// Só o texto e os critérios entram no pedido.
func MontarPedido(texto string, criterios []string) (sistema, usuario string) {
	usuario = fmt.Sprintf("Critérios ativos: %s.\n\n<texto_do_estudante>\n%s\n</texto_do_estudante>", strings.Join(criterios, ", "), texto)
	return instrucoesCorrecao, usuario
}

func esquema(criterios []string) map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"apontamentos": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"trecho":     map[string]any{"type": "string"},
						"sugestao":   map[string]any{"type": "string"},
						"criterio":   map[string]any{"type": "string", "enum": criterios},
						"explicacao": map[string]any{"type": "string"},
						"variacao":   map[string]any{"type": "boolean"},
					},
					"required":             []string{"trecho", "sugestao", "criterio", "explicacao", "variacao"},
					"additionalProperties": false,
				},
			},
			"comentario_geral": map[string]any{"type": "string"},
		},
		"required":             []string{"apontamentos", "comentario_geral"},
		"additionalProperties": false,
	}
}

// ---------- avaliação (notas) ----------

func esquemaAvaliacao(p PedidoAvaliacao) map[string]any {
	chaves := make([]string, len(p.Itens))
	for i, it := range p.Itens {
		chaves[i] = it.Chave
	}
	nota := map[string]any{"type": "integer", "minimum": 0, "maximum": dominio.NotaMaxima(p.Modalidade)}
	if p.Modalidade == dominio.ModalidadeEnem {
		nota = map[string]any{"type": "integer", "enum": []int{0, 40, 80, 120, 160, 200}}
	}
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"notas": map[string]any{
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
			},
		},
		"required":             []string{"notas"},
		"additionalProperties": false,
	}
}

// MontarPedidoAvaliacao devolve as instruções e a mensagem da avaliação. Só o tema, os itens e o texto entram.
func MontarPedidoAvaliacao(p PedidoAvaliacao) (sistema, usuario string) {
	var b strings.Builder
	if p.Modalidade == dominio.ModalidadeEnem {
		b.WriteString("Modalidade: redação do ENEM (texto dissertativo-argumentativo). Avalie com a régua oficial do ENEM, nota 0, 40, 80, 120, 160 ou 200 em cada competência.\n")
		fmt.Fprintf(&b, "O texto ocupa cerca de %d linhas da folha de redação (o modelo pede de %d a %d).\n", dominio.ContarLinhas(p.Texto), dominio.LinhasMinimasEnem, dominio.LinhasMaximasEnem)
	} else {
		b.WriteString("Modalidade: correção convencional. Dê uma nota inteira de 0 a 10 em cada critério.\n")
	}
	if p.Tema != "" {
		fmt.Fprintf(&b, "Tema da proposta: %s\n", p.Tema)
	}
	b.WriteString("\nItens:\n")
	for _, it := range p.Itens {
		fmt.Fprintf(&b, "- %s: %s. %s\n", it.Chave, it.Titulo, it.Descricao)
	}
	fmt.Fprintf(&b, "\n<texto_do_estudante>\n%s\n</texto_do_estudante>", p.Texto)
	return instrucoesAvaliacao, b.String()
}
