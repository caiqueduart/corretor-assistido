package corretor

import (
	"context"
	"fmt"
	"math"
	"strings"

	"corretor-textual/internal/dominio"
)

var (
	conectivos  = []string{"além disso", "portanto", "no entanto", "entretanto", "dessa forma", "desse modo", "assim,", "por fim", "em primeiro lugar", "contudo", "logo,", "ademais", "por outro lado", "em suma", "todavia", "visto que", "uma vez que"}
	argumentos  = []string{"porque", "pois", "por exemplo", "segundo", "de acordo com", "dados", "pesquisa", "estudo", "histórico", "constituição", "lei "}
	opiniao     = []string{"na minha opinião", "defendo", "acredito", "penso que", "é fundamental", "é preciso"}
	agentes     = []string{"governo", "ministério", "escola", "família", "sociedade", "mídia", "estado", "prefeitura", "ongs", "poder público"}
	acoes       = []string{"deve ", "devem ", "é preciso", "é necessário", "cabe ", "precisa ", "precisam "}
	meios       = []string{"por meio de", "através de", "mediante", "com campanhas", "por intermédio"}
	finalidades = []string{"a fim de", "para que", "com o objetivo", "com a finalidade", "de modo a"}
)

func conta(texto string, termos []string) int {
	n := 0
	for _, t := range termos {
		if strings.Contains(texto, t) {
			n++
		}
	}
	return n
}

// medidas são os sinais simples que o simulado lê no texto.
type medidas struct {
	palavras, paragrafos, frases, desvios int
	por100                                float64
	argumentos, conectivos, opiniao       int
	temaRetomado                          bool
	intervencao                           int // elementos da proposta de intervenção (0 a 5)
	palavrasPorFrase                      float64
}

func medir(p PedidoAvaliacao) medidas {
	baixo := strings.ToLower(p.Texto)
	m := medidas{palavras: dominio.ContarPalavras(p.Texto), desvios: p.Desvios}
	for _, par := range strings.Split(p.Texto, "\n") {
		if strings.TrimSpace(par) != "" {
			m.paragrafos++
		}
	}
	m.frases = max(1, strings.Count(p.Texto, ".")+strings.Count(p.Texto, "!")+strings.Count(p.Texto, "?"))
	m.palavrasPorFrase = float64(m.palavras) / float64(m.frases)
	if m.palavras > 0 {
		m.por100 = 100 * float64(p.Desvios) / float64(m.palavras)
	}
	m.argumentos, m.conectivos, m.opiniao = conta(baixo, argumentos), conta(baixo, conectivos), conta(baixo, opiniao)
	chave := 0
	for _, w := range strings.Fields(strings.ToLower(p.Tema)) {
		if len([]rune(w)) > 4 && strings.Contains(baixo, w) {
			chave++
		}
	}
	m.temaRetomado = chave >= 2
	for _, grupo := range [][]string{agentes, acoes, meios, finalidades} {
		if conta(baixo, grupo) > 0 {
			m.intervencao++
		}
	}
	if m.intervencao >= 3 && (strings.Contains(baixo, "por exemplo") || strings.Contains(baixo, "como ")) {
		m.intervencao++
	}
	if conta(baixo, acoes) == 0 {
		m.intervencao = min(m.intervencao, 1)
	}
	return m
}

func se(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

// Avaliar do simulado estima as notas com regras simples sobre o texto, para a
// demonstração sem chave da API. Não substitui a leitura do professor.
func (Simulado) Avaliar(ctx context.Context, p PedidoAvaliacao) ([]NotaBruta, error) {
	m := medir(p)
	var notas map[string]NotaBruta
	if p.Modalidade == dominio.ModalidadeEnem {
		notas = avaliarEnem(m)
	} else {
		notas = avaliarConvencional(m)
	}
	out := make([]NotaBruta, 0, len(p.Itens))
	for _, it := range p.Itens {
		n := notas[it.Chave]
		n.Chave = it.Chave
		out = append(out, n)
	}
	return out, ctx.Err()
}

func avaliarEnem(m medidas) map[string]NotaBruta {
	c1 := 5
	switch {
	case m.por100 > 6:
		c1 = 1
	case m.por100 > 4:
		c1 = 2
	case m.por100 > 2.5:
		c1 = 3
	case m.por100 > 1:
		c1 = 4
	}
	c2 := 2
	if m.palavras >= 150 && m.paragrafos >= 3 {
		c2 = 3
	}
	if m.palavras >= 250 && m.paragrafos >= 4 {
		c2 = 4
	}
	if m.temaRetomado {
		c2++
	}
	c3, c4 := 1+min(m.argumentos, 4), 1+min(m.conectivos, 4)
	if m.paragrafos < 3 {
		c3, c4 = min(c3, 3), min(c4, 3)
	}
	nivel := func(n int) int { return min(max(n, 0), 5) * 40 }
	return map[string]NotaBruta{
		"c1": {Nota: nivel(c1),
			Justificativa: fmt.Sprintf("%d desvios apontados em %d palavras (%.1f a cada 100).", m.desvios, m.palavras, m.por100),
			Melhorar:      se(m.desvios > 0, "Há desvios de ortografia, acentuação ou pontuação marcados no texto.", ""),
			Sugestao:      "Releia o texto em voz alta procurando acentos e vírgulas, e confira as palavras marcadas."},
		"c2": {Nota: nivel(c2),
			Justificativa: fmt.Sprintf("%d parágrafos e %d palavras; %s.", m.paragrafos, m.palavras, se(m.temaRetomado, "retoma as palavras-chave do tema", "retoma pouco as palavras-chave do tema")),
			Melhorar:      se(m.paragrafos < 4, "O texto tem poucos parágrafos para a estrutura dissertativa (introdução, dois de desenvolvimento e conclusão).", se(!m.temaRetomado, "O tema aparece pouco ao longo do texto.", "")),
			Sugestao:      "Apresente o tema já na introdução e retome as palavras-chave dele em cada parágrafo."},
		"c3": {Nota: nivel(c3),
			Justificativa: fmt.Sprintf("%d marcas de fundamentação (exemplos, dados, causas).", m.argumentos),
			Melhorar:      se(m.argumentos < 3, "Os argumentos aparecem pouco fundamentados.", ""),
			Sugestao:      "Sustente cada argumento com um dado, exemplo concreto ou referência (lei, pesquisa, fato histórico)."},
		"c4": {Nota: nivel(c4),
			Justificativa: fmt.Sprintf("%d conectivos diferentes entre as ideias.", m.conectivos),
			Melhorar:      se(m.conectivos < 3, "Faltam conectivos ligando frases e parágrafos.", ""),
			Sugestao:      "Varie os conectivos entre os parágrafos: além disso, no entanto, dessa forma, portanto."},
		"c5": {Nota: nivel(m.intervencao),
			Justificativa: fmt.Sprintf("%d de 5 elementos da proposta de intervenção (agente, ação, meio, finalidade, detalhamento).", m.intervencao),
			Melhorar:      se(m.intervencao < 5, "A proposta de intervenção está incompleta.", ""),
			Sugestao:      "Na conclusão, diga quem deve agir, o que fazer, por qual meio, com que finalidade e detalhe um desses elementos."},
	}
}

func avaliarConvencional(m medidas) map[string]NotaBruta {
	nota := func(v float64) int { return min(max(int(math.Round(v)), 0), 10) }
	var estrutura float64
	switch {
	case m.paragrafos >= 4:
		estrutura = 9
	case m.paragrafos == 3:
		estrutura = 7
	case m.paragrafos == 2:
		estrutura = 5
	default:
		estrutura = 3
	}
	if m.palavras >= 200 {
		estrutura++
	}
	clareza := 4.0
	switch {
	case m.palavrasPorFrase <= 20:
		clareza = 9
	case m.palavrasPorFrase <= 28:
		clareza = 7
	case m.palavrasPorFrase <= 35:
		clareza = 5
	}
	coerencia := 6.0
	if m.temaRetomado {
		coerencia += 2
	}
	if m.paragrafos >= 3 {
		coerencia++
	}
	if m.palavras < 50 {
		coerencia -= 2
	}
	return map[string]NotaBruta{
		"gramatica": {Nota: max(1, nota(10-0.45*m.por100)),
			Justificativa: fmt.Sprintf("%d desvios apontados em %d palavras (%.1f a cada 100).", m.desvios, m.palavras, m.por100),
			Melhorar:      se(m.desvios > 0, "Há desvios de ortografia, acentuação ou pontuação marcados no texto.", ""),
			Sugestao:      "Revise as palavras marcadas e releia o texto procurando acentos e vírgulas."},
		"coesao": {Nota: nota(4 + 1.5*float64(min(m.conectivos, 4)) - float64(min(1, max(0, 2-m.paragrafos)))),
			Justificativa: fmt.Sprintf("%d conectivos diferentes ligando as ideias.", m.conectivos),
			Melhorar:      se(m.conectivos < 2, "As frases aparecem soltas, com poucos conectivos.", ""),
			Sugestao:      "Use conectivos para ligar as ideias: além disso, porém, por isso, dessa forma."},
		"coerencia": {Nota: nota(coerencia),
			Justificativa: se(m.temaRetomado, "As ideias se mantêm no tema proposto.", "O texto retoma pouco o tema proposto."),
			Melhorar:      se(!m.temaRetomado, "Algumas partes se afastam do tema.", ""),
			Sugestao:      "Antes de escrever, liste as ideias principais e confira se cada parágrafo conversa com o tema."},
		"argumentacao": {Nota: nota(3 + 1.5*float64(min(m.argumentos, 4)) + float64(min(m.opiniao, 1))),
			Justificativa: fmt.Sprintf("%d marcas de fundamentação e %s.", m.argumentos, se(m.opiniao > 0, "ponto de vista explícito", "ponto de vista pouco explícito")),
			Melhorar:      se(m.argumentos < 2, "Os argumentos precisam de mais exemplos ou dados.", ""),
			Sugestao:      "Deixe claro o seu ponto de vista e sustente-o com exemplos do dia a dia ou dados."},
		"estrutura": {Nota: nota(estrutura),
			Justificativa: fmt.Sprintf("%d parágrafos e %d palavras.", m.paragrafos, m.palavras),
			Melhorar:      se(m.paragrafos < 3, "Faltam parágrafos para separar introdução, desenvolvimento e conclusão.", ""),
			Sugestao:      "Organize o texto em introdução, desenvolvimento e conclusão, cada parte em um parágrafo."},
		"clareza": {Nota: nota(clareza),
			Justificativa: fmt.Sprintf("Frases com %.0f palavras em média.", m.palavrasPorFrase),
			Melhorar:      se(m.palavrasPorFrase > 28, "Há frases longas, que dificultam a leitura.", ""),
			Sugestao:      "Prefira frases curtas, com uma ideia principal cada."},
	}
}
