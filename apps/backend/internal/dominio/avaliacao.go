package dominio

import (
	"math"
	"strings"
	"time"
)

// Modalidades de correção.
const (
	ModalidadeEnem         = "enem"         // 5 competências, 0 a 200 cada, total até 1000
	ModalidadeConvencional = "convencional" // critérios próprios, 0 a 10 cada, média ponderada
)

func ModalidadeValida(m string) bool { return m == ModalidadeEnem || m == ModalidadeConvencional }

// ItemAvaliacao é uma competência do ENEM ou um critério da correção convencional.
type ItemAvaliacao struct {
	Chave     string `json:"chave"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
}

// CompetenciasEnem são as cinco competências da matriz de referência do ENEM.
var CompetenciasEnem = []ItemAvaliacao{
	{"c1", "Norma-padrão", "Domínio da modalidade escrita formal da língua portuguesa."},
	{"c2", "Tema e tipo textual", "Compreensão da proposta e desenvolvimento do tema no texto dissertativo-argumentativo."},
	{"c3", "Argumentação", "Seleção, relação, organização e interpretação de informações em defesa de um ponto de vista."},
	{"c4", "Coesão", "Conhecimento dos mecanismos linguísticos para a construção da argumentação."},
	{"c5", "Proposta de intervenção", "Proposta de intervenção para o problema, respeitando os direitos humanos."},
}

// CriteriosConvencionais são as métricas da correção convencional.
var CriteriosConvencionais = []ItemAvaliacao{
	{"gramatica", "Gramática e ortografia", "Norma-padrão: ortografia, acentuação, concordância, regência e pontuação."},
	{"coesao", "Coesão textual", "Ligação entre frases e parágrafos, com conectivos e retomadas adequados."},
	{"coerencia", "Coerência", "Ideias que fazem sentido juntas, sem contradições, fiéis ao tema."},
	{"argumentacao", "Argumentação", "Ponto de vista claro, sustentado por argumentos, exemplos e dados."},
	{"estrutura", "Estrutura textual", "Introdução, desenvolvimento e conclusão adequados ao gênero, em parágrafos."},
	{"clareza", "Clareza e organização", "Frases claras e ideias em uma ordem fácil de acompanhar."},
}

// PesosPadrao liga todos os critérios convencionais com peso 1.
func PesosPadrao() map[string]int {
	p := map[string]int{}
	for _, c := range CriteriosConvencionais {
		p[c.Chave] = 1
	}
	return p
}

// PesoMaximo de um critério convencional (0 desliga o critério).
const PesoMaximo = 3

// NotaMaxima de cada item na modalidade.
func NotaMaxima(modalidade string) int {
	if modalidade == ModalidadeEnem {
		return 200
	}
	return 10
}

// NotaValida diz se a nota é aceita na modalidade: ENEM usa os níveis oficiais (0, 40, ..., 200).
func NotaValida(modalidade string, n int) bool {
	if n < 0 || n > NotaMaxima(modalidade) {
		return false
	}
	return modalidade != ModalidadeEnem || n%40 == 0
}

// ItensDe devolve os itens avaliados: as competências do ENEM ou os critérios convencionais ligados.
func ItensDe(modalidade string, pesos map[string]int) []ItemAvaliacao {
	if modalidade == ModalidadeEnem {
		return CompetenciasEnem
	}
	var out []ItemAvaliacao
	for _, c := range CriteriosConvencionais {
		if pesos[c.Chave] > 0 {
			out = append(out, c)
		}
	}
	return out
}

// TituloItem devolve o nome do item pela chave.
func TituloItem(chave string) string {
	for _, lista := range [][]ItemAvaliacao{CompetenciasEnem, CriteriosConvencionais} {
		for _, it := range lista {
			if it.Chave == chave {
				return it.Titulo
			}
		}
	}
	return chave
}

// Nota de um item: a IA sugere com justificativa, pontos a melhorar e sugestão; o professor valida.
type Nota struct {
	Chave         string `json:"chave"`
	Titulo        string `json:"titulo"`
	Peso          int    `json:"peso"`
	NotaMaxima    int    `json:"nota_maxima"`
	NotaIA        int    `json:"nota_ia"`
	Justificativa string `json:"justificativa"`
	Melhorar      string `json:"melhorar"`
	Sugestao      string `json:"sugestao"`
	NotaProfessor *int   `json:"nota_professor"`
	// Versões do professor do "a melhorar" e da sugestão (nil: vale o texto da IA).
	MelhorarProfessor *string    `json:"melhorar_professor"`
	SugestaoProfessor *string    `json:"sugestao_professor"`
	DecididoPor       *string    `json:"decidido_por"`
	DecididoEm        *time.Time `json:"decidido_em"`
}

// MelhorarFinal é o "a melhorar" que vai ao aluno: o do professor, se ele revisou.
func (n Nota) MelhorarFinal() string {
	if n.MelhorarProfessor != nil {
		return *n.MelhorarProfessor
	}
	return n.Melhorar
}

// SugestaoFinal é a sugestão que vai ao aluno: a do professor, se ele revisou.
func (n Nota) SugestaoFinal() string {
	if n.SugestaoProfessor != nil {
		return *n.SugestaoProfessor
	}
	return n.Sugestao
}

// ModalidadeDasNotas reconhece a modalidade em que as notas foram dadas.
func ModalidadeDasNotas(notas []Nota) string {
	if len(notas) > 0 && notas[0].NotaMaxima == NotaMaxima(ModalidadeEnem) {
		return ModalidadeEnem
	}
	return ModalidadeConvencional
}

// Total calcula a nota da redação: soma no ENEM (até 1000) e média ponderada na convencional
// (0 a 10, uma casa). Com doProfessor, usa só as notas validadas; ok = false se faltar alguma.
func Total(notas []Nota, doProfessor bool) (valor float64, maximo int, ok bool) {
	if len(notas) == 0 {
		return 0, 0, false
	}
	mod := ModalidadeDasNotas(notas)
	soma, pesos := 0.0, 0
	ok = true
	for _, n := range notas {
		v := n.NotaIA
		if doProfessor {
			if n.NotaProfessor == nil {
				ok = false
				continue
			}
			v = *n.NotaProfessor
		}
		p := max(n.Peso, 1)
		if mod == ModalidadeEnem {
			p = 1
		}
		soma += float64(v * p)
		pesos += p
	}
	if mod == ModalidadeEnem {
		return soma, NotaMaxima(mod) * len(CompetenciasEnem), ok
	}
	if pesos == 0 {
		return 0, 10, false
	}
	return math.Round(soma/float64(pesos)*10) / 10, 10, ok
}

// Linhas do modelo ENEM: a folha oficial tem 30 linhas; abaixo de 20 o texto fica curto.
const (
	LinhasMinimasEnem  = 20
	LinhasMaximasEnem  = 30
	caracteresPorLinha = 70 // média de uma linha manuscrita da folha de redação
)

// QuebrarLinhas devolve as linhas que o texto ocupa na folha de redação, como posições
// [início, fim) em runas: cada parágrafo começa numa linha nova, e a palavra vai para a
// linha seguinte quando passaria de 70 caracteres. O front-end usa a mesma regra para numerar.
func QuebrarLinhas(texto string) [][2]int {
	var linhas [][2]int
	base := 0
	for _, paragrafo := range strings.Split(texto, "\n") {
		runas := []rune(paragrafo)
		inicio, fim, tamanho := -1, 0, 0
		for i := 0; i < len(runas); {
			if runas[i] == ' ' || runas[i] == '\t' || runas[i] == '\r' {
				i++
				continue
			}
			j := i
			for j < len(runas) && runas[j] != ' ' && runas[j] != '\t' && runas[j] != '\r' {
				j++
			}
			n := j - i
			if inicio >= 0 && tamanho+1+n > caracteresPorLinha {
				linhas = append(linhas, [2]int{inicio, fim})
				inicio = -1
			}
			if inicio < 0 {
				inicio, tamanho = base+i, n
			} else {
				tamanho += 1 + n
			}
			fim = base + j
			i = j
		}
		if inicio >= 0 {
			linhas = append(linhas, [2]int{inicio, fim})
		}
		base += len(runas) + 1
	}
	return linhas
}

// ContarLinhas diz quantas linhas o texto ocupa na folha de redação.
func ContarLinhas(texto string) int { return len(QuebrarLinhas(texto)) }
