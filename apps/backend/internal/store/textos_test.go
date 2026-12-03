package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"corretor-textual/internal/dominio"
)

var ctx = context.Background()

func novoStore(t *testing.T) *Store {
	t.Helper()
	st, err := Abrir(filepath.Join(t.TempDir(), "teste.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Fechar() })
	return st
}

func novoProfessor(t *testing.T, st *Store) dominio.Usuario {
	t.Helper()
	u, err := st.CriarUsuario(ctx, dominio.Usuario{Nome: "Prof", Email: "prof@escola.test", Perfil: dominio.PerfilProfessor, Ativo: true}, "hash")
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func textoBase(aluno string) dominio.Texto {
	return dominio.Texto{
		AlunoCodigo: aluno, Grupo: dominio.GrupoNaoInformado, Titulo: "Título", Versao: 1,
		Conteudo: "Eu ja fui pra escola.", Status: dominio.StatusPendente, Consentimento: true,
	}
}

func criar(t *testing.T, st *Store, aluno string) dominio.Texto {
	t.Helper()
	tx, err := st.CriarTexto(ctx, textoBase(aluno))
	if err != nil {
		t.Fatal(err)
	}
	return tx
}

func doisApontamentos() []dominio.Apontamento {
	return []dominio.Apontamento{
		{Criterio: "Ortografia", Trecho: "ja", Inicio: 3, Fim: 5, Sugestao: "já", Explicacao: "Leva acento."},
		{Criterio: "Ortografia", Trecho: "pra", Inicio: 10, Fim: 13, Sugestao: "para", Explicacao: "Forma da fala.", Variacao: true},
	}
}

// corrigido leva um texto até o estado "revisao", com dois apontamentos e uma nota sugerida.
func corrigido(t *testing.T, st *Store, aluno string) dominio.Texto {
	t.Helper()
	tx := criar(t, st, aluno)
	if _, err := st.IniciarCorrecao(ctx, tx.ID); err != nil {
		t.Fatal(err)
	}
	err := st.SalvarCorrecao(ctx, tx.ID, ResultadoCorrecao{
		Motor: dominio.MotorIA, Criterios: []string{"Ortografia"}, Apontamentos: doisApontamentos(), Comentario: "Bom texto.",
		Notas: []dominio.Nota{{Chave: "gramatica", Peso: 1, NotaMaxima: 10, NotaIA: 8, Justificativa: "j", Melhorar: "m", Sugestao: "s"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	r, err := st.BuscarTexto(ctx, tx.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func exigirConflito(t *testing.T, err error, contexto string) {
	t.Helper()
	var c ErrConflito
	if !errors.As(err, &c) {
		t.Fatalf("%s: esperava ErrConflito, veio %v", contexto, err)
	}
}

func TestCriarEBuscarTexto(t *testing.T) {
	st := novoStore(t)
	tx := criar(t, st, "2026080001")
	if tx.ID == "" || tx.Status != dominio.StatusPendente || tx.Versao != 1 {
		t.Fatalf("texto criado: %+v", tx)
	}
	if tx.Palavras != 5 || !tx.Consentimento || tx.Modalidade != "convencional" {
		t.Fatalf("campos calculados: %+v", tx)
	}
	if _, err := st.BuscarTexto(ctx, "nao-existe", false); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("texto inexistente: %v", err)
	}
}

func TestExcluirTexto(t *testing.T) {
	st := novoStore(t)
	tx := corrigido(t, st, "2026080001")
	if err := st.ExcluirTexto(ctx, tx.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.BuscarTexto(ctx, tx.ID, false); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("depois de excluir: %v", err)
	}
	if err := st.ExcluirTexto(ctx, tx.ID); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("excluir de novo: %v", err)
	}
	// Os apontamentos e as notas saem junto (ON DELETE CASCADE).
	var n int
	if err := st.db.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM apontamentos) + (SELECT COUNT(*) FROM notas)`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("sobraram %d linhas filhas (erro %v)", n, err)
	}
}

func TestListarTextosComFiltros(t *testing.T) {
	st := novoStore(t)
	a := criar(t, st, "2026080001")
	criar(t, st, "2026080002")
	corrigido(t, st, "2026080003")

	todos, err := st.ListarTextos(ctx, FiltroTextos{})
	if err != nil || len(todos) != 3 {
		t.Fatalf("todos: %d, %v", len(todos), err)
	}
	if ts, _ := st.ListarTextos(ctx, FiltroTextos{Status: "pendente"}); len(ts) != 2 {
		t.Fatalf("pendentes: %d", len(ts))
	}
	if ts, _ := st.ListarTextos(ctx, FiltroTextos{Status: "revisao"}); len(ts) != 1 {
		t.Fatalf("em revisão: %d", len(ts))
	}
	if ts, _ := st.ListarTextos(ctx, FiltroTextos{AlunoCodigo: a.AlunoCodigo}); len(ts) != 1 || ts[0].ID != a.ID {
		t.Fatalf("por aluno: %+v", ts)
	}
	if ts, _ := st.ListarTextos(ctx, FiltroTextos{Status: "concluido"}); len(ts) != 0 {
		t.Fatalf("concluídos: %d", len(ts))
	}
}

func TestListarTextosCompletosTrazApontamentosENotas(t *testing.T) {
	st := novoStore(t)
	criar(t, st, "2026080001")
	c := corrigido(t, st, "2026080002")

	ts, err := st.ListarTextosCompletos(ctx, FiltroTextos{Status: "revisao"})
	if err != nil || len(ts) != 1 {
		t.Fatalf("completos: %d, %v", len(ts), err)
	}
	if ts[0].ID != c.ID || len(ts[0].Apontamentos) != 2 || len(ts[0].Notas) != 1 {
		t.Fatalf("texto completo: %+v", ts[0])
	}
	sem, _ := st.ListarTextosCompletos(ctx, FiltroTextos{Status: "pendente"})
	if len(sem) != 1 || len(sem[0].Apontamentos) != 0 {
		t.Fatalf("texto sem correção deve vir com lista vazia: %+v", sem)
	}
}

func TestIniciarCorrecao(t *testing.T) {
	st := novoStore(t)
	tx := criar(t, st, "2026080001")

	r, err := st.IniciarCorrecao(ctx, tx.ID)
	if err != nil || r.Status != dominio.StatusCorrigindo {
		t.Fatalf("iniciar: %+v, %v", r, err)
	}
	if _, err := st.IniciarCorrecao(ctx, tx.ID); err == nil {
		t.Fatal("iniciar duas vezes devia dar conflito")
	} else {
		exigirConflito(t, err, "já em andamento")
	}
	if _, err := st.IniciarCorrecao(ctx, "nao-existe"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("texto inexistente: %v", err)
	}
}

func TestIniciarCorrecaoNaoValeDepoisDoEnvio(t *testing.T) {
	st := novoStore(t)
	prof := novoProfessor(t, st)
	tx := corrigido(t, st, "2026080001")
	if _, err := st.DecidirTodos(ctx, tx.ID, dominio.DecisaoAceita, prof.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ValidarNotas(ctx, tx.ID, map[string]ValidacaoNota{"gramatica": {Nota: ptr(8)}}, prof.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.Enviar(ctx, tx.ID, nil, prof.ID); err != nil {
		t.Fatal(err)
	}
	_, err := st.IniciarCorrecao(ctx, tx.ID)
	exigirConflito(t, err, "corrigir texto concluído")
}

func ptr(n int) *int { return &n }

func TestSalvarCorrecaoExigeTextoEmCorrecao(t *testing.T) {
	st := novoStore(t)
	tx := criar(t, st, "2026080001")
	err := st.SalvarCorrecao(ctx, tx.ID, ResultadoCorrecao{Motor: dominio.MotorIA})
	exigirConflito(t, err, "salvar sem iniciar")
	if err := st.SalvarCorrecao(ctx, "nao-existe", ResultadoCorrecao{}); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("texto inexistente: %v", err)
	}
}

func TestSalvarCorrecaoColocaEmRevisao(t *testing.T) {
	st := novoStore(t)
	r := corrigido(t, st, "2026080001")
	if r.Status != dominio.StatusRevisao || r.AvaliadoEm == nil || r.Motor != dominio.MotorIA {
		t.Fatalf("texto corrigido: %+v", r)
	}
	if len(r.Apontamentos) != 2 || r.Pendentes != 2 || r.NotasPendentes != 1 || r.ComentarioProfessor != "Bom texto." {
		t.Fatalf("resultado da correção: %+v", r)
	}
	if r.Apontamentos[0].Ordem != 0 || r.Apontamentos[1].Ordem != 1 || r.Apontamentos[0].Trecho != "ja" {
		t.Fatalf("ordem dos apontamentos: %+v", r.Apontamentos)
	}
}

func TestCorrigirDeNovoDescartaDecisoes(t *testing.T) {
	st := novoStore(t)
	prof := novoProfessor(t, st)
	r := corrigido(t, st, "2026080001")
	if _, err := st.DecidirTodos(ctx, r.ID, dominio.DecisaoRecusada, prof.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.IniciarCorrecao(ctx, r.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.SalvarCorrecao(ctx, r.ID, ResultadoCorrecao{Motor: dominio.MotorIA, Apontamentos: doisApontamentos()}); err != nil {
		t.Fatal(err)
	}
	novo, _ := st.BuscarTexto(ctx, r.ID, true)
	if novo.Pendentes != 2 {
		t.Fatalf("a nova correção devia zerar as decisões: %+v", novo.Apontamentos)
	}
}

func TestFalharCorrecaoVoltaAoEstadoAnterior(t *testing.T) {
	st := novoStore(t)

	// Nunca corrigido: volta a "pendente".
	a := criar(t, st, "2026080001")
	st.IniciarCorrecao(ctx, a.ID)
	if err := st.FalharCorrecao(ctx, a.ID, "A IA caiu."); err != nil {
		t.Fatal(err)
	}
	a, _ = st.BuscarTexto(ctx, a.ID, false)
	if a.Status != dominio.StatusPendente || a.ErroCorrecao != "A IA caiu." {
		t.Fatalf("falha na 1ª correção: %+v", a)
	}

	// Já corrigido antes: volta a "revisao" e preserva o que havia.
	b := corrigido(t, st, "2026080002")
	st.IniciarCorrecao(ctx, b.ID)
	if err := st.FalharCorrecao(ctx, b.ID, "Falhou de novo."); err != nil {
		t.Fatal(err)
	}
	b, _ = st.BuscarTexto(ctx, b.ID, true)
	if b.Status != dominio.StatusRevisao || len(b.Apontamentos) != 2 {
		t.Fatalf("falha em nova correção: %+v", b)
	}
}

func TestFalharCorrecaoSoAfetaTextoCorrigindo(t *testing.T) {
	st := novoStore(t)
	r := corrigido(t, st, "2026080001")
	if err := st.FalharCorrecao(ctx, r.ID, "não devia gravar"); err != nil {
		t.Fatal(err)
	}
	r, _ = st.BuscarTexto(ctx, r.ID, false)
	if r.Status != dominio.StatusRevisao || r.ErroCorrecao != "" {
		t.Fatalf("texto fora de correção foi alterado: %+v", r)
	}
}

func TestResetarCorrecoesInterrompidas(t *testing.T) {
	st := novoStore(t)
	a := criar(t, st, "2026080001")
	b := corrigido(t, st, "2026080002")
	c := criar(t, st, "2026080003")
	st.IniciarCorrecao(ctx, a.ID)
	st.IniciarCorrecao(ctx, b.ID)

	n, err := st.ResetarCorrecoesInterrompidas(ctx)
	if err != nil || n != 2 {
		t.Fatalf("resetados: %d, %v", n, err)
	}
	a, _ = st.BuscarTexto(ctx, a.ID, false)
	b, _ = st.BuscarTexto(ctx, b.ID, false)
	c, _ = st.BuscarTexto(ctx, c.ID, false)
	if a.Status != dominio.StatusPendente || b.Status != dominio.StatusRevisao || c.Status != dominio.StatusPendente {
		t.Fatalf("estados: %s %s %s", a.Status, b.Status, c.Status)
	}
	if a.ErroCorrecao == "" {
		t.Fatal("devia explicar a interrupção ao professor")
	}
}

func TestDecidir(t *testing.T) {
	st := novoStore(t)
	prof := novoProfessor(t, st)
	r := corrigido(t, st, "2026080001")
	ap := r.Apontamentos[0]

	aceita := dominio.DecisaoAceita
	a, err := st.Decidir(ctx, r.ID, ap.ID, &aceita, nil, nil, prof.ID)
	if err != nil || a.Decisao == nil || *a.Decisao != dominio.DecisaoAceita || a.DecididoPor == nil || *a.DecididoPor != prof.ID {
		t.Fatalf("aceitar: %+v, %v", a, err)
	}

	editada := dominio.DecisaoEditada
	final := "já mesmo"
	explicacao := "Explicação do professor."
	a, err = st.Decidir(ctx, r.ID, ap.ID, &editada, &final, &explicacao, prof.ID)
	if err != nil || a.SugestaoFinal == nil || *a.SugestaoFinal != final || a.Correcao() != final || a.ExplicacaoParaAluno() != explicacao {
		t.Fatalf("editar: %+v, %v", a, err)
	}

	a, err = st.Decidir(ctx, r.ID, ap.ID, nil, nil, nil, prof.ID)
	if err != nil || a.Decisao != nil || a.SugestaoFinal != nil || a.ExplicacaoFinal != nil || a.DecididoPor != nil {
		t.Fatalf("desfazer: %+v, %v", a, err)
	}

	if _, err := st.Decidir(ctx, r.ID, "ap-inexistente", &aceita, nil, nil, prof.ID); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("apontamento inexistente: %v", err)
	}
}

func TestDecidirExigeTextoEmRevisao(t *testing.T) {
	st := novoStore(t)
	prof := novoProfessor(t, st)
	aceita := dominio.DecisaoAceita

	pendente := criar(t, st, "2026080001")
	_, err := st.Decidir(ctx, pendente.ID, "x", &aceita, nil, nil, prof.ID)
	exigirConflito(t, err, "texto ainda não corrigido")

	emCorrecao := criar(t, st, "2026080002")
	st.IniciarCorrecao(ctx, emCorrecao.ID)
	_, err = st.Decidir(ctx, emCorrecao.ID, "x", &aceita, nil, nil, prof.ID)
	exigirConflito(t, err, "correção em andamento")

	if _, err := st.Decidir(ctx, "nao-existe", "x", &aceita, nil, nil, prof.ID); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("texto inexistente: %v", err)
	}
}

func TestDecidirTodos(t *testing.T) {
	st := novoStore(t)
	prof := novoProfessor(t, st)
	r := corrigido(t, st, "2026080001")

	recusada, aceita := dominio.DecisaoRecusada, dominio.DecisaoAceita
	if _, err := st.Decidir(ctx, r.ID, r.Apontamentos[0].ID, &recusada, nil, nil, prof.ID); err != nil {
		t.Fatal(err)
	}

	// Só os pendentes: mantém a recusa já feita.
	n, err := st.DecidirTodos(ctx, r.ID, aceita, prof.ID, true)
	if err != nil || n != 1 {
		t.Fatalf("só pendentes: %d, %v", n, err)
	}
	r, _ = st.BuscarTexto(ctx, r.ID, true)
	if *r.Apontamentos[0].Decisao != recusada || *r.Apontamentos[1].Decisao != aceita || r.Pendentes != 0 {
		t.Fatalf("decisões: %+v", r.Apontamentos)
	}

	// Todos: sobrescreve.
	n, err = st.DecidirTodos(ctx, r.ID, aceita, prof.ID, false)
	if err != nil || n != 2 {
		t.Fatalf("todos: %d, %v", n, err)
	}
	r, _ = st.BuscarTexto(ctx, r.ID, true)
	if *r.Apontamentos[0].Decisao != aceita {
		t.Fatalf("devia ter sobrescrito a recusa: %+v", r.Apontamentos)
	}
}

func TestAtualizarComentario(t *testing.T) {
	st := novoStore(t)
	r := corrigido(t, st, "2026080001")
	if err := st.AtualizarComentario(ctx, r.ID, "Ótimo avanço."); err != nil {
		t.Fatal(err)
	}
	r, _ = st.BuscarTexto(ctx, r.ID, false)
	if r.ComentarioProfessor != "Ótimo avanço." {
		t.Fatalf("comentário: %q", r.ComentarioProfessor)
	}
	pendente := criar(t, st, "2026080002")
	exigirConflito(t, st.AtualizarComentario(ctx, pendente.ID, "x"), "comentar texto pendente")
}

func TestEnviar(t *testing.T) {
	st := novoStore(t)
	prof := novoProfessor(t, st)
	r := corrigido(t, st, "2026080001")

	// Apontamentos pendentes bloqueiam o envio.
	exigirConflito(t, st.Enviar(ctx, r.ID, nil, prof.ID), "apontamentos pendentes")

	if _, err := st.DecidirTodos(ctx, r.ID, dominio.DecisaoAceita, prof.ID, false); err != nil {
		t.Fatal(err)
	}
	// Notas sem validação também bloqueiam.
	exigirConflito(t, st.Enviar(ctx, r.ID, nil, prof.ID), "notas pendentes")

	if _, err := st.ValidarNotas(ctx, r.ID, map[string]ValidacaoNota{"gramatica": {Nota: ptr(9)}}, prof.ID); err != nil {
		t.Fatal(err)
	}
	recado := "Parabéns!"
	if err := st.Enviar(ctx, r.ID, &recado, prof.ID); err != nil {
		t.Fatal(err)
	}
	r, _ = st.BuscarTexto(ctx, r.ID, false)
	if r.Status != dominio.StatusConcluido || r.EnviadoEm == nil || r.EnviadoPor == nil || *r.EnviadoPor != prof.ID || r.ComentarioProfessor != recado {
		t.Fatalf("texto enviado: %+v", r)
	}

	// Depois do envio nada muda.
	exigirConflito(t, st.Enviar(ctx, r.ID, nil, prof.ID), "enviar de novo")
	exigirConflito(t, st.AtualizarComentario(ctx, r.ID, "x"), "comentar depois do envio")
	aceita := dominio.DecisaoAceita
	_, err := st.DecidirTodos(ctx, r.ID, aceita, prof.ID, false)
	exigirConflito(t, err, "decidir depois do envio")
}

func TestValidarNotasRejeitaNotaForaDaEscala(t *testing.T) {
	st := novoStore(t)
	prof := novoProfessor(t, st)
	r := corrigido(t, st, "2026080001")
	_, err := st.ValidarNotas(ctx, r.ID, map[string]ValidacaoNota{"gramatica": {Nota: ptr(11)}}, prof.ID)
	var invalida ErrNotaInvalida
	if !errors.As(err, &invalida) {
		t.Fatalf("nota 11 em escala 0-10 devia ser inválida: %v", err)
	}
}

func TestTextoHerdaModalidadeDaProposta(t *testing.T) {
	st := novoStore(t)
	p, err := st.CriarProposta(ctx, dominio.Proposta{Tema: "Tema", Genero: "Dissertativo", Enunciado: "E", Modalidade: dominio.ModalidadeEnem})
	if err != nil {
		t.Fatal(err)
	}
	tx := textoBase("2026080001")
	tx.PropostaID = &p.ID
	tx, err = st.CriarTexto(ctx, tx)
	if err != nil || tx.Modalidade != dominio.ModalidadeEnem {
		t.Fatalf("texto da proposta ENEM: %+v, %v", tx, err)
	}
	// Proposta com redações não pode ser excluída.
	exigirConflito(t, st.ExcluirProposta(ctx, p.ID), "excluir proposta com redações")

	// Sem redações, pode.
	if err := st.ExcluirTexto(ctx, tx.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.ExcluirProposta(ctx, p.ID); err != nil {
		t.Fatalf("excluir proposta vazia: %v", err)
	}
	if _, err := st.BuscarProposta(ctx, p.ID); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("proposta excluída: %v", err)
	}
}
