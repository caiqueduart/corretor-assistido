package dominio

import "time"

// Competencia avaliada na redação do ENEM.
type Competencia struct {
	Numero    int    `json:"numero"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
}

// CompetenciasEnem são as cinco competências da matriz de referência do ENEM.
var CompetenciasEnem = []Competencia{
	{1, "Norma-padrão", "Domínio da modalidade escrita formal da língua portuguesa."},
	{2, "Tema e tipo textual", "Compreensão da proposta e desenvolvimento do tema no texto dissertativo-argumentativo."},
	{3, "Argumentação", "Seleção, relação, organização e interpretação de informações em defesa de um ponto de vista."},
	{4, "Coesão", "Conhecimento dos mecanismos linguísticos para a construção da argumentação."},
	{5, "Proposta de intervenção", "Proposta de intervenção para o problema, respeitando os direitos humanos."},
}

// NotaEnemMaxima é a nota máxima de cada competência.
const NotaEnemMaxima = 200

// NotaEnemValida indica se a nota é um dos níveis oficiais (0, 40, 80, 120, 160, 200).
func NotaEnemValida(n int) bool { return n >= 0 && n <= NotaEnemMaxima && n%40 == 0 }

// GeneroEnemPadrao é o gênero que liga a avaliação por competências por padrão.
const GeneroEnemPadrao = "Dissertativo-argumentativo"

// NotaEnem é a nota de uma competência: a IA sugere, o professor valida.
type NotaEnem struct {
	Competencia   int        `json:"competencia"`
	NotaIA        int        `json:"nota_ia"`
	Justificativa string     `json:"justificativa"`
	NotaProfessor *int       `json:"nota_professor"`
	DecididoPor   *string    `json:"decidido_por"`
	DecididoEm    *time.Time `json:"decidido_em"`
}

// TituloCompetencia devolve o nome curto da competência.
func TituloCompetencia(n int) string {
	for _, c := range CompetenciasEnem {
		if c.Numero == n {
			return c.Titulo
		}
	}
	return ""
}
