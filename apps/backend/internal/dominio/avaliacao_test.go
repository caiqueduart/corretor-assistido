package dominio

import (
	"strings"
	"testing"
)

func TestContarLinhas(t *testing.T) {
	// 20 palavras de 6 letras + espaço = 139 caracteres: 7 palavras cabem em 70 (7×6+6 = 48; 10 → 69).
	paragrafo := strings.TrimSpace(strings.Repeat("abcdef ", 20))
	if n := ContarLinhas(paragrafo); n != 2 {
		t.Fatalf("parágrafo: %d linhas", n)
	}
	if n := ContarLinhas(paragrafo + "\n\n" + paragrafo + "\nCurto."); n != 5 {
		t.Fatalf("linhas: %d", n)
	}
	if ContarLinhas("") != 0 || ContarLinhas("\n \n") != 0 {
		t.Fatal("texto vazio tem linhas")
	}
	l := QuebrarLinhas("Olá mundo\nsegunda")
	if len(l) != 2 || l[0] != [2]int{0, 9} || l[1] != [2]int{10, 17} {
		t.Fatalf("posições: %v", l)
	}
}

func TestTotal(t *testing.T) {
	v := func(n int) *int { return &n }
	enem := []Nota{{Chave: "c1", NotaMaxima: 200, NotaIA: 120, NotaProfessor: v(160)}, {Chave: "c2", NotaMaxima: 200, NotaIA: 80}}
	if total, maximo, ok := Total(enem, false); total != 200 || maximo != 1000 || !ok {
		t.Fatalf("enem IA: %v %d %v", total, maximo, ok)
	}
	if _, _, ok := Total(enem, true); ok {
		t.Fatal("total do professor com nota pendente")
	}
	conv := []Nota{{Chave: "gramatica", Peso: 2, NotaMaxima: 10, NotaIA: 9}, {Chave: "coesao", Peso: 1, NotaMaxima: 10, NotaIA: 6}}
	if total, maximo, _ := Total(conv, false); total != 8 || maximo != 10 {
		t.Fatalf("convencional: %v %d", total, maximo)
	}
	if !NotaValida(ModalidadeEnem, 160) || NotaValida(ModalidadeEnem, 150) || !NotaValida(ModalidadeConvencional, 7) || NotaValida(ModalidadeConvencional, 11) {
		t.Fatal("escalas")
	}
	if len(ItensDe(ModalidadeConvencional, map[string]int{"coesao": 1, "clareza": 0})) != 1 || len(ItensDe(ModalidadeEnem, nil)) != 5 {
		t.Fatal("itens")
	}
}
