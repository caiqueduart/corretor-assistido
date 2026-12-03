package corretor

import (
	"embed"
	"strings"
)

// As instruções enviadas à IA ficam em instrucoes/*.md, um arquivo por tarefa,
// no estilo de uma skill: um cabeçalho (nome e descrição, entre linhas "---")
// e, abaixo dele, o texto que vai para a IA. O cabeçalho é só para quem mantém
// o arquivo e não é enviado. Os arquivos entram no binário na compilação.
//
//go:embed instrucoes/*.md
var arquivosInstrucoes embed.FS

var (
	instrucoesCorrecao  = carregarInstrucoes("correcao")
	instrucoesAvaliacao = carregarInstrucoes("avaliacao")
)

// carregarInstrucoes lê instrucoes/<nome>.md e devolve o texto sem o cabeçalho.
// Um arquivo faltando quebra a inicialização: melhor do que corrigir sem instruções.
func carregarInstrucoes(nome string) string {
	dados, err := arquivosInstrucoes.ReadFile("instrucoes/" + nome + ".md")
	if err != nil {
		panic("instruções da IA não encontradas: " + err.Error())
	}
	texto := strings.ReplaceAll(string(dados), "\r\n", "\n")
	if resto, ok := strings.CutPrefix(texto, "---\n"); ok {
		if _, corpo, ok := strings.Cut(resto, "\n---\n"); ok {
			texto = corpo
		}
	}
	texto = strings.TrimSpace(texto)
	if texto == "" {
		panic("instruções da IA vazias: instrucoes/" + nome + ".md")
	}
	return texto
}
