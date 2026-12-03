//go:build defeitos

// Testes que reproduzem defeitos conhecidos (D1 e D2 em docs/leitura-de-codigo.md).
//
// Eles descrevem o comportamento CORRETO e, na versão 1.0.0, FALHAM. Ficam atrás da
// tag "defeitos" para não derrubar a pipeline. Para reproduzir:
//
//	go test -tags defeitos -run 'Defeito' ./internal/api/
//
// O PR que corrigir cada defeito deve remover a linha "//go:build defeitos" (ou mover o
// teste para api_test.go), de modo que ele passe a rodar sempre.
package api

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"corretor-textual/internal/auth"
	"corretor-textual/internal/config"
	"corretor-textual/internal/dominio"
	"corretor-textual/internal/ia"
	"corretor-textual/internal/store"
)

// iaGancho é a IA falsa com um gancho executado quando a chamada de correção à IA começa.
type iaGancho struct {
	*iaFalsa
	aoCorrigir func()
}

func (g *iaGancho) GerarJSON(ctx context.Context, p ia.Pedido, destino any) error {
	if p.Nome == "correcao" && g.aoCorrigir != nil {
		g.aoCorrigir()
	}
	return g.iaFalsa.GerarJSON(ctx, p, destino)
}

// ambienteComBanco é como novoAmbiente, mas devolve também uma conexão direta ao banco,
// para o teste provocar falhas que a API não deixaria acontecer sozinha.
func ambienteComBanco(t *testing.T, prov ia.Provedor) (c cliente, st *store.Store, db *sql.DB, token string) {
	t.Helper()
	caminho := filepath.Join(t.TempDir(), "teste.db")
	st, err := store.Abrir(caminho)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Fechar() })
	db, err = sql.Open("sqlite3", "file:"+caminho+"?_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	hash, _ := auth.GerarHash("senha-da-professora")
	if _, err := st.CriarUsuario(context.Background(), dominio.Usuario{Nome: "Prof", Email: "prof@escola.test", Perfil: dominio.PerfilProfessor, Ativo: true}, hash); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{CorrecaoConcorrencia: 2, CorrecaoTimeout: 10 * time.Second, SessaoDuracao: time.Hour, MaxUploadMB: 2}
	srv := Novo(st, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), prov)
	hs := httptest.NewServer(srv.Handler())
	t.Cleanup(func() { hs.Close(); srv.Encerrar(context.Background()) })
	c = cliente{t: t, url: hs.URL}
	return c, st, db, c.login("prof@escola.test", "senha-da-professora")
}

func statusDoTexto(t *testing.T, c cliente, token, id string) string {
	t.Helper()
	r := c.chamar("GET", "/api/textos/"+id, token, nil)
	exigir(t, r, 200, "buscar texto")
	return r.corpo["status"].(string)
}

// D1: se a busca da proposta falha depois de IniciarCorrecao, o texto não pode ficar
// preso em "corrigindo" (o professor só conseguiria corrigir de novo reiniciando o servidor).
func TestDefeitoD1_FalhaAoBuscarPropostaNaoPrendeOTextoEmCorrigindo(t *testing.T) {
	c, st, db, prof := ambienteComBanco(t, novaIAFalsa())

	p, err := st.CriarProposta(context.Background(), dominio.Proposta{Tema: "Tema", Genero: "Dissertativo", Enunciado: "E", Modalidade: dominio.ModalidadeConvencional})
	if err != nil {
		t.Fatal(err)
	}
	r := c.chamar("POST", "/api/textos", prof, map[string]any{
		"aluno_codigo": "2026080007", "conteudo": "Eu ja fui pra escola.", "consentimento": true, "proposta_id": p.ID,
	})
	exigir(t, r, 201, "criar texto da proposta")
	id := r.corpo["id"].(string)

	// Estraga a linha da proposta: a leitura passa a falhar com erro de banco (não "não encontrado").
	if _, err := db.Exec(`UPDATE propostas SET criado_em = 'lixo' WHERE id = ?`, p.ID); err != nil {
		t.Fatal(err)
	}

	r = c.chamar("POST", "/api/textos/"+id+"/corrigir", prof, nil)
	if r.status != 500 {
		t.Fatalf("o cenário devia provocar erro interno, veio %d: %s", r.status, r.bruto)
	}
	if s := statusDoTexto(t, c, prof, id); s == string(dominio.StatusCorrigindo) {
		t.Fatalf("D1: o texto ficou preso em %q depois da falha; devia voltar a %q", s, dominio.StatusPendente)
	}
}

// D2: se a correção da IA dá certo mas a gravação falha, a métrica não pode contar sucesso.
func TestDefeitoD2_MetricaNaoContaSucessoQuandoAGravacaoFalha(t *testing.T) {
	var db *sql.DB
	var id string
	gancho := &iaGancho{iaFalsa: novaIAFalsa()}
	gancho.aoCorrigir = func() {
		// Enquanto a IA "pensa", o texto sai do estado "corrigindo": SalvarCorrecao vai recusar a gravação.
		if _, err := db.Exec(`UPDATE textos SET status = 'pendente' WHERE id = ?`, id); err != nil {
			t.Error(err)
		}
	}
	c, _, conn, prof := ambienteComBanco(t, gancho)
	db = conn

	r := c.chamar("POST", "/api/textos", prof, map[string]any{"aluno_codigo": "2026080007", "conteudo": "Eu ja fui pra escola.", "consentimento": true})
	exigir(t, r, 201, "criar texto")
	id = r.corpo["id"].(string)

	r = c.chamar("POST", "/api/textos/"+id+"/corrigir?aguardar=true", prof, nil)
	exigir(t, r, 200, "corrigir")
	// Cenário: a gravação foi recusada, então nenhum apontamento chegou ao banco.
	if r.corpo["status"] == string(dominio.StatusRevisao) || len(lista(r.corpo["apontamentos"])) != 0 {
		t.Fatalf("o cenário devia terminar sem gravar a correção: %s", r.bruto)
	}

	m := c.chamar("GET", "/metrics", "", nil)
	exigir(t, m, 200, "metrics")
	corpo := string(m.bruto)
	if strings.Contains(corpo, `corretor_correcoes_total{modelo="ia-falsa",resultado="ok"}`) {
		t.Fatalf("D2: a correção falhou ao gravar, mas a métrica registrou resultado=\"ok\":\n%s", linhasCom(corpo, "corretor_correcoes_total"))
	}
	if !strings.Contains(corpo, `corretor_correcoes_total{modelo="ia-falsa",resultado="erro"} 1`) {
		t.Fatalf("D2: devia registrar resultado=\"erro\":\n%s", linhasCom(corpo, "corretor_correcoes_total"))
	}
}

func linhasCom(corpo, prefixo string) string {
	var out []string
	for _, l := range strings.Split(corpo, "\n") {
		if strings.HasPrefix(l, prefixo) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}
