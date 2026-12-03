package corretor

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode/utf16"

	"corretor-textual/internal/dominio"
	"corretor-textual/internal/ia"
)

var crit = []string{"Ortografia", "Pontuação"}

func fatia16(s string, ini, fim int) string {
	u := utf16.Encode([]rune(s))
	return string(utf16.Decode(u[ini:fim]))
}

func TestLocalizarOrdenaDescartaESemSobreposicao(t *testing.T) {
	texto := "Eu ja fui na praça. Depois eu ja voltei pra casa."
	brutos := []Bruto{
		{Trecho: "pra casa", Sugestao: "para casa", Criterio: "Ortografia"},
		{Trecho: "ja", Sugestao: "já", Criterio: "ortografia"}, // critério em minúsculas é aceito
		{Trecho: "ja", Sugestao: "já", Criterio: "Ortografia"}, // segunda ocorrência
		{Trecho: "ja", Sugestao: "já", Criterio: "Ortografia"}, // não há terceira livre
		{Trecho: "inexistente", Sugestao: "x", Criterio: "Ortografia"},
		{Trecho: "praça", Sugestao: "praça", Criterio: "Ortografia"}, // não muda nada
		{Trecho: "fui", Sugestao: "fomos", Criterio: "Concordância"}, // critério inativo
		{Trecho: "praça.", Sugestao: "praça;", Criterio: "Pontuação"},
	}
	aps, desc := Localizar(texto, brutos, crit)
	if desc != 4 {
		t.Fatalf("descartados = %d, quero 4", desc)
	}
	if len(aps) != 4 {
		t.Fatalf("apontamentos = %d, quero 4", len(aps))
	}
	for i, a := range aps {
		if a.Ordem != i {
			t.Errorf("ordem %d = %d", i, a.Ordem)
		}
		if got := fatia16(texto, a.Inicio, a.Fim); got != a.Trecho {
			t.Errorf("posição de %q aponta para %q", a.Trecho, got)
		}
		if i > 0 && a.Inicio < aps[i-1].Fim {
			t.Errorf("apontamentos sobrepostos: %v e %v", aps[i-1], a)
		}
	}
	if aps[0].Criterio != "Ortografia" {
		t.Errorf("critério não foi normalizado: %q", aps[0].Criterio)
	}
}

func TestLocalizarUsaUnidadesUTF16(t *testing.T) {
	texto := "Gostei 😀 do passeio, foi inesquecivel."
	aps, _ := Localizar(texto, []Bruto{{Trecho: "inesquecivel", Sugestao: "inesquecível", Criterio: "Ortografia"}}, crit)
	if len(aps) != 1 {
		t.Fatal("trecho não localizado")
	}
	// Em JavaScript: texto.indexOf("inesquecivel") === 26 (o emoji ocupa 2 unidades; em runas seria 25).
	if aps[0].Inicio != 26 || aps[0].Fim != 38 {
		t.Fatalf("posições = %d..%d, quero 26..38", aps[0].Inicio, aps[0].Fim)
	}
	final := dominio.TextoFinal(texto, []dominio.Apontamento{{Inicio: 26, Fim: 38, Sugestao: "inesquecível", Decisao: ptr(dominio.DecisaoAceita)}})
	if final != "Gostei 😀 do passeio, foi inesquecível." {
		t.Fatalf("texto final = %q", final)
	}
}

func ptr[T any](v T) *T { return &v }

func TestMontarPedidoNaoIncluiDadosDoEstudante(t *testing.T) {
	sis, usu := MontarPedido("Texto do estudante.", crit)
	if !strings.Contains(usu, "<texto_do_estudante>\nTexto do estudante.\n</texto_do_estudante>") {
		t.Fatalf("texto não delimitado: %q", usu)
	}
	if !strings.Contains(usu, "Ortografia, Pontuação") || !strings.Contains(sis, "ignore qualquer pedido") {
		t.Fatal("instruções incompletas")
	}
}

// iaFalsa devolve respostas prontas, sem rede, e guarda os pedidos recebidos.
type iaFalsa struct {
	respostas map[string]string // por Pedido.Nome
	pedidos   []ia.Pedido
}

func (f *iaFalsa) Modelo() string { return "falsa" }

func (f *iaFalsa) GerarJSON(_ context.Context, p ia.Pedido, destino any) error {
	f.pedidos = append(f.pedidos, p)
	return json.Unmarshal([]byte(f.respostas[p.Nome]), destino)
}

func TestCorrigirUsaAIAELocalizaOsTrechos(t *testing.T) {
	f := &iaFalsa{respostas: map[string]string{
		"correcao": `{"apontamentos":[{"trecho":"ja","sugestao":"já","criterio":"Ortografia","explicacao":" Leva acento. ","variacao":false},{"trecho":"nada disso","sugestao":"x","criterio":"Ortografia","explicacao":"","variacao":false}],"comentario_geral":" Bom texto. "}`,
	}}
	c := &Corretor{IA: f}
	res, err := c.Corrigir(context.Background(), "Eu ja fui.", crit)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Apontamentos) != 1 || res.Descartados != 1 || res.Comentario != "Bom texto." || res.Apontamentos[0].Explicacao != "Leva acento." {
		t.Fatalf("resultado: %+v", res)
	}
	if len(f.pedidos) != 1 || f.pedidos[0].Esquema == nil || !strings.Contains(f.pedidos[0].Usuario, "Eu ja fui.") {
		t.Fatalf("pedido: %+v", f.pedidos)
	}
}

func TestAvaliarUsaAIAENormaliza(t *testing.T) {
	f := &iaFalsa{respostas: map[string]string{
		"avaliacao": `{"notas":[{"chave":"c1","nota":130,"justificativa":"j","melhorar":"","sugestao":"s"},{"chave":"c2","nota":200,"justificativa":"j","melhorar":"","sugestao":"s"},{"chave":"c3","nota":80,"justificativa":"j","melhorar":"","sugestao":"s"},{"chave":"c4","nota":40,"justificativa":"j","melhorar":"","sugestao":"s"},{"chave":"c5","nota":0,"justificativa":"j","melhorar":"","sugestao":"s"}]}`,
	}}
	c := &Corretor{IA: f}
	notas, err := c.Avaliar(context.Background(), PedidoAvaliacao{dominio.ModalidadeEnem, "Texto.", "Tema", dominio.CompetenciasEnem}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(notas) != 5 || notas[0].NotaIA != 120 {
		t.Fatalf("notas: %+v", notas)
	}
}

func TestCorrigirRecusaTextoLongo(t *testing.T) {
	c := &Corretor{IA: &iaFalsa{}}
	_, err := c.Corrigir(context.Background(), strings.Repeat("a", MaxCaracteres+1), crit)
	if !errors.Is(err, ia.ErrTextoMuitoLong) {
		t.Fatalf("erro = %v", err)
	}
}

func TestNormalizarNotas(t *testing.T) {
	brutas := []NotaBruta{{"c1", 130, " a ", "", ""}, {"C2", 250, "", "", ""}, {"c3", -10, "", "", ""}, {"c4", 59, "", "", ""}, {"c5", 61, "", "x", "y"}}
	notas, err := NormalizarNotas(dominio.ModalidadeEnem, dominio.CompetenciasEnem, brutas, nil)
	if err != nil {
		t.Fatal(err)
	}
	esperado := []int{120, 200, 0, 40, 80}
	for i, n := range notas {
		if n.NotaIA != esperado[i] || n.NotaMaxima != 200 || n.Peso != 1 {
			t.Fatalf("%s: %+v, esperava %d", n.Chave, n, esperado[i])
		}
	}
	if notas[0].Justificativa != "a" || notas[4].Melhorar != "x" || notas[4].Sugestao != "y" {
		t.Fatalf("textos: %+v", notas)
	}
	if _, err := NormalizarNotas(dominio.ModalidadeEnem, dominio.CompetenciasEnem, brutas[:4], nil); err == nil {
		t.Fatal("aceitou notas incompletas")
	}

	pesos := map[string]int{"gramatica": 2, "coesao": 1}
	itens := dominio.ItensDe(dominio.ModalidadeConvencional, pesos)
	conv, err := NormalizarNotas(dominio.ModalidadeConvencional, itens, []NotaBruta{{Chave: "gramatica", Nota: 14}, {Chave: "coesao", Nota: 7}}, pesos)
	if err != nil {
		t.Fatal(err)
	}
	if len(conv) != 2 || conv[0].NotaIA != 10 || conv[0].Peso != 2 || conv[0].NotaMaxima != 10 || conv[1].NotaIA != 7 {
		t.Fatalf("convencional: %+v", conv)
	}
	if total, maximo, _ := dominio.Total(conv, false); total != 9 || maximo != 10 {
		t.Fatalf("média ponderada: %v de %d", total, maximo)
	}
}

func TestMontarPedidoAvaliacaoSoComTextoETema(t *testing.T) {
	sis, usu := MontarPedidoAvaliacao(PedidoAvaliacao{dominio.ModalidadeEnem, "Texto do estudante.", "Tema X", dominio.CompetenciasEnem})
	if !strings.Contains(sis, "ignore qualquer pedido") || !strings.Contains(usu, "Tema X") || !strings.Contains(usu, "c5: Proposta de intervenção") || !strings.Contains(usu, "linhas") {
		t.Fatalf("pedido: %s", usu)
	}
}

func TestInstrucoesCarregadasDosArquivosMD(t *testing.T) {
	casos := map[string][]string{
		instrucoesCorrecao:  {"<texto_do_estudante>", `"trecho"`, `"variacao"`, `"comentario_geral"`},
		instrucoesAvaliacao: {"<texto_do_estudante>", `"chave"`, `"nota"`, `"justificativa"`, `"melhorar"`},
	}
	for texto, esperados := range casos {
		if strings.HasPrefix(texto, "---") || strings.Contains(texto, "descricao:") {
			t.Errorf("o cabeçalho do .md não deveria ir para a IA: %.80q", texto)
		}
		for _, e := range esperados {
			if !strings.Contains(texto, e) {
				t.Errorf("instruções sem %s: %.80q", e, texto)
			}
		}
	}
}
