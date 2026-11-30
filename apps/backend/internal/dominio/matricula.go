package dominio

import (
	"regexp"
	"strings"
)

// reMatricula aceita a matrícula escolar: de 4 a 20 letras ou números, com ponto, hífen ou barra no meio.
var reMatricula = regexp.MustCompile(`^[0-9A-Z][0-9A-Z./-]{2,18}[0-9A-Z]$`)

// NormalizarMatricula tira os espaços das pontas, passa as letras para maiúsculas e diz se a
// matrícula é válida (precisa ter ao menos um número, para um nome não passar por matrícula).
// A matrícula identifica o aluno no sistema; o nome nunca entra (nem vai para a IA).
func NormalizarMatricula(s string) (string, bool) {
	m := strings.ToUpper(strings.TrimSpace(s))
	return m, reMatricula.MatchString(m) && strings.ContainsAny(m, "0123456789")
}

// MensagemMatricula explica o formato aceito.
const MensagemMatricula = "Informe a matrícula do aluno: de 4 a 20 letras e números, sem espaços (ponto, hífen e barra são aceitos). Nunca use o nome."
