package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"corretor-textual/internal/corretor"
	"corretor-textual/internal/dominio"
	"corretor-textual/internal/extracao"
	"corretor-textual/internal/store"
)

// ---------- criação e importação ----------

type novoTexto struct {
	AlunoCodigo   string `json:"aluno_codigo"`
	Grupo         string `json:"grupo"`
	Titulo        string `json:"titulo"`
	Conteudo      string `json:"conteudo"`
	OrigemID      string `json:"origem_id"`
	PropostaID    string `json:"proposta_id"`
	Consentimento bool   `json:"consentimento"`
}

type erroValidacao struct {
	Codigo   string `json:"codigo"`
	Mensagem string `json:"mensagem"`
}

func (e *erroValidacao) Error() string { return e.Mensagem }

func invalido(codigo, msg string) *erroValidacao { return &erroValidacao{codigo, msg} }

// Limites de tamanho dos campos de texto, em caracteres.
const (
	maxAlunoCodigo     = 40
	maxTitulo          = 120
	maxSugestaoFinal   = 500
	maxExplicacaoFinal = 1000
	maxComentario      = 2000
)

func excede(campo, valor string, max int) *erroValidacao {
	if len([]rune(valor)) > max {
		return invalido("campo_longo", fmt.Sprintf("O campo %s aceita até %d caracteres.", campo, max))
	}
	return nil
}

// rejeitarSeExceder responde 422 e devolve true quando o valor passa do limite do campo.
func rejeitarSeExceder(w http.ResponseWriter, campo, valor string, max int) bool {
	e := excede(campo, valor, max)
	if e == nil {
		return false
	}
	falha(w, http.StatusUnprocessableEntity, e.Codigo, e.Mensagem)
	return true
}

// preparar valida os dados e monta o texto a gravar.
func (s *Servidor) preparar(ctx context.Context, n novoTexto, cfg dominio.Configuracao, u dominio.Usuario) (dominio.Texto, error) {
	if !n.Consentimento {
		return dominio.Texto{}, invalido("consentimento_obrigatorio", "Registre o consentimento informado da família para incluir o texto na experimentação.")
	}
	t := dominio.Texto{
		AlunoCodigo:   strings.TrimSpace(n.AlunoCodigo),
		Grupo:         strings.TrimSpace(n.Grupo),
		Titulo:        strings.TrimSpace(n.Titulo),
		Conteudo:      extracao.Normalizar(n.Conteudo),
		Versao:        1,
		Status:        dominio.StatusPendente,
		Consentimento: true,
		CriadoPor:     &u.ID,
	}
	if t.Conteudo == "" {
		return t, invalido("conteudo_vazio", "O texto está vazio.")
	}
	if len([]rune(t.Conteudo)) > corretor.MaxCaracteres {
		return t, invalido("texto_longo", fmt.Sprintf("O texto passa de %d caracteres. Divida em partes.", corretor.MaxCaracteres))
	}
	if t.AlunoCodigo != "" {
		m, ok := dominio.NormalizarMatricula(t.AlunoCodigo)
		if !ok {
			return t, invalido("matricula_invalida", dominio.MensagemMatricula)
		}
		t.AlunoCodigo = m
	}
	propostaID := strings.TrimSpace(n.PropostaID)
	if origemID := strings.TrimSpace(n.OrigemID); origemID != "" {
		o, err := s.st.BuscarTexto(ctx, origemID, false)
		if errors.Is(err, store.ErrNaoEncontrado) {
			return t, invalido("origem_invalida", "O texto de origem da reescrita não existe.")
		}
		if err != nil {
			return t, err
		}
		if o.Versao != 1 {
			return t, invalido("origem_invalida", "A reescrita deve apontar para a 1ª versão do texto.")
		}
		if t.AlunoCodigo != "" && t.AlunoCodigo != o.AlunoCodigo {
			return t, invalido("aluno_divergente", "A reescrita precisa ser do mesmo estudante da 1ª versão.")
		}
		t.AlunoCodigo, t.Grupo, t.Versao, t.OrigemID = o.AlunoCodigo, o.Grupo, 2, &o.ID
		if propostaID == "" && o.PropostaID != nil {
			propostaID = *o.PropostaID // a reescrita fica na mesma proposta
		}
		if t.Titulo == "" {
			t.Titulo = o.Titulo
		}
	}
	if propostaID != "" {
		p, err := s.st.BuscarProposta(ctx, propostaID)
		if errors.Is(err, store.ErrNaoEncontrado) {
			return t, invalido("proposta_invalida", "A proposta informada não existe.")
		}
		if err != nil {
			return t, err
		}
		if p.Encerrada {
			return t, invalido("proposta_encerrada", "Esta proposta está encerrada. Reabra-a para importar novas redações.")
		}
		if t.Titulo == "" {
			t.Titulo = string([]rune(p.Tema)[:min(len([]rune(p.Tema)), maxTitulo)])
		}
		t.PropostaID = &p.ID
	}
	if t.AlunoCodigo == "" {
		return t, invalido("aluno_obrigatorio", dominio.MensagemMatricula)
	}
	for _, e := range []*erroValidacao{excede("aluno_codigo", t.AlunoCodigo, maxAlunoCodigo), excede("titulo", t.Titulo, maxTitulo)} {
		if e != nil {
			return t, e
		}
	}
	if t.Grupo == "" {
		t.Grupo = dominio.GrupoNaoInformado
	}
	if !slices.Contains(cfg.Grupos, t.Grupo) {
		return t, invalido("grupo_invalido", "Perfil sociolinguístico desconhecido. Use um dos perfis da configuração.")
	}
	return t, nil
}

func (s *Servidor) responderValidacao(w http.ResponseWriter, r *http.Request, err error) {
	var ev *erroValidacao
	if errors.As(err, &ev) {
		falha(w, http.StatusUnprocessableEntity, ev.Codigo, ev.Mensagem)
		return
	}
	s.falhaInterna(w, r, err)
}

func (s *Servidor) criarTexto(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	var n novoTexto
	if !lerJSON(w, r, &n) {
		return
	}
	cfg, err := s.st.ObterConfiguracao(r.Context())
	if err != nil {
		s.falhaInterna(w, r, err)
		return
	}
	t, err := s.preparar(r.Context(), n, cfg, u)
	if err != nil {
		s.responderValidacao(w, r, err)
		return
	}
	t, err = s.st.CriarTexto(r.Context(), t)
	if err != nil {
		s.falhaInterna(w, r, err)
		return
	}
	s.auditar(r, &u, "criar_texto", "texto", t.ID, fmt.Sprintf("versao=%d origem=colado", t.Versao))
	escrever(w, http.StatusCreated, t)
}

const maxArquivos = 20

type erroArquivo struct {
	Arquivo  string `json:"arquivo"`
	Mensagem string `json:"mensagem"`
}

func valorBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "on", "sim", "s":
		return true
	}
	return false
}

// importarTextos recebe multipart/form-data com um ou mais "arquivos" (PDF, TXT ou DOCX)
// e os campos aluno_codigo, grupo, titulo, origem_id e consentimento.
func (s *Servidor) importarTextos(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	maxArq := int64(s.cfg.MaxUploadMB) << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxArq*maxArquivos+(1<<20))
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			falha(w, http.StatusRequestEntityTooLarge, "upload_grande", "O envio passou do tamanho permitido.")
			return
		}
		falha(w, http.StatusBadRequest, "multipart_invalido", "Envie os arquivos como multipart/form-data no campo \"arquivos\".")
		return
	}
	defer r.MultipartForm.RemoveAll()
	arquivos := r.MultipartForm.File["arquivos"]
	if len(arquivos) == 0 {
		falha(w, http.StatusBadRequest, "sem_arquivos", "Nenhum arquivo enviado no campo \"arquivos\".")
		return
	}
	if len(arquivos) > maxArquivos {
		falha(w, http.StatusBadRequest, "arquivos_demais", fmt.Sprintf("Envie no máximo %d arquivos por vez.", maxArquivos))
		return
	}
	cfg, err := s.st.ObterConfiguracao(r.Context())
	if err != nil {
		s.falhaInterna(w, r, err)
		return
	}
	base := novoTexto{
		AlunoCodigo:   r.FormValue("aluno_codigo"),
		Grupo:         r.FormValue("grupo"),
		Titulo:        r.FormValue("titulo"),
		OrigemID:      r.FormValue("origem_id"),
		PropostaID:    r.FormValue("proposta_id"),
		Consentimento: valorBool(r.FormValue("consentimento")),
	}
	if !base.Consentimento {
		falha(w, http.StatusUnprocessableEntity, "consentimento_obrigatorio", "Registre o consentimento informado da família para incluir os textos na experimentação.")
		return
	}
	criados := []dominio.Texto{}
	erros := []erroArquivo{}
	for _, fh := range arquivos {
		nome := filepath.Base(fh.Filename)
		if fh.Size > maxArq {
			erros = append(erros, erroArquivo{nome, fmt.Sprintf("O arquivo passa de %d MB.", s.cfg.MaxUploadMB)})
			continue
		}
		f, err := fh.Open()
		if err != nil {
			erros = append(erros, erroArquivo{nome, "Não foi possível abrir o arquivo."})
			continue
		}
		dados, err := io.ReadAll(io.LimitReader(f, maxArq+1))
		f.Close()
		if err != nil {
			erros = append(erros, erroArquivo{nome, "Não foi possível ler o arquivo."})
			continue
		}
		conteudo, err := extracao.Extrair(nome, dados)
		if err != nil {
			erros = append(erros, erroArquivo{nome, primeiraMaiuscula(err.Error()) + "."})
			continue
		}
		n := base
		n.Conteudo = conteudo
		if strings.TrimSpace(n.AlunoCodigo) == "" && n.OrigemID == "" {
			// Com a matrícula em branco, o nome do arquivo (ex.: 2026080012.pdf) vira a matrícula.
			n.AlunoCodigo = strings.TrimSuffix(nome, filepath.Ext(nome))
		}
		t, err := s.preparar(r.Context(), n, cfg, u)
		if err != nil {
			var ev *erroValidacao
			if errors.As(err, &ev) {
				erros = append(erros, erroArquivo{nome, ev.Mensagem})
				continue
			}
			s.falhaInterna(w, r, err)
			return
		}
		t, err = s.st.CriarTexto(r.Context(), t)
		if err != nil {
			s.falhaInterna(w, r, err)
			return
		}
		s.auditar(r, &u, "criar_texto", "texto", t.ID, fmt.Sprintf("versao=%d origem=%s", t.Versao, strings.TrimPrefix(strings.ToLower(filepath.Ext(nome)), ".")))
		criados = append(criados, t)
	}
	status := http.StatusCreated
	if len(criados) == 0 {
		status = http.StatusUnprocessableEntity
	}
	escrever(w, status, map[string]any{"criados": criados, "erros": erros})
}

func primeiraMaiuscula(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

// ---------- leitura ----------

func (s *Servidor) listarTextos(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	q := r.URL.Query()
	f := store.FiltroTextos{Status: q.Get("status"), Grupo: q.Get("grupo"), AlunoCodigo: q.Get("aluno"), PropostaID: q.Get("proposta")}
	if f.Status != "" && !dominio.Status(f.Status).Valido() {
		falha(w, http.StatusBadRequest, "status_invalido", "Use status pendente, corrigindo, revisao ou concluido.")
		return
	}
	// Com completo=true, cada texto vem com os apontamentos (a interface calcula
	// evolução dos alunos e métricas a partir deles).
	listar := s.st.ListarTextos
	if valorBool(q.Get("completo")) {
		listar = s.st.ListarTextosCompletos
	}
	ts, err := listar(r.Context(), f)
	if err != nil {
		s.falhaInterna(w, r, err)
		return
	}
	escrever(w, http.StatusOK, map[string]any{"textos": ts})
}

func (s *Servidor) obterTexto(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	s.responderTexto(w, r, r.PathValue("id"))
}

// responderTexto devolve o texto (com apontamentos e notas) ou o erro traduzido.
func (s *Servidor) responderTexto(w http.ResponseWriter, r *http.Request, id string) {
	t, err := s.st.BuscarTexto(r.Context(), id, true)
	if err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	escrever(w, http.StatusOK, t)
}

func (s *Servidor) excluirTexto(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	id := r.PathValue("id")
	if err := s.st.ExcluirTexto(r.Context(), id); err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	s.auditar(r, &u, "excluir_texto", "texto", id, "")
	w.WriteHeader(http.StatusNoContent)
}

// ---------- correção ----------

func (s *Servidor) corrigir(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	if s.corretor == nil {
		falha(w, http.StatusServiceUnavailable, "ia_nao_configurada", "A IA de correção não está configurada neste servidor. Defina IA_API_KEY.")
		return
	}
	cfg, err := s.st.ObterConfiguracao(r.Context())
	if err != nil {
		s.falhaInterna(w, r, err)
		return
	}
	t, err := s.st.IniciarCorrecao(r.Context(), r.PathValue("id"))
	if err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	// A correção também sugere as notas da modalidade (ENEM ou convencional); o tema ajuda a avaliar.
	tema := ""
	if t.PropostaID != nil {
		p, err := s.st.BuscarProposta(r.Context(), *t.PropostaID)
		if err != nil {
			// O texto já foi marcado como "corrigindo": devolve ao estado anterior para não ficar preso.
			s.falharCorrecao(t.ID, "Não foi possível iniciar a correção. Tente de novo.")
			s.falhaInterna(w, r, err)
			return
		}
		tema = p.Tema
	}
	pronto := s.agendarCorrecao(t, cfg, tema, u)
	if !valorBool(r.URL.Query().Get("aguardar")) {
		escrever(w, http.StatusAccepted, t)
		return
	}
	select {
	case <-pronto:
	case <-r.Context().Done():
		return
	}
	t, err = s.st.BuscarTexto(context.WithoutCancel(r.Context()), t.ID, true)
	if err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	escrever(w, http.StatusOK, t)
}

// prazoGravacao limita a gravação do resultado (e do erro) de uma correção. Usa um contexto
// próprio porque a correção pode ter estourado o prazo dela.
const prazoGravacao = 10 * time.Second

// agendarCorrecao roda a correção em segundo plano, respeitando o limite de
// correções simultâneas. O canal devolvido fecha quando ela termina.
// Além dos apontamentos, sugere as notas por item da modalidade do texto.
func (s *Servidor) agendarCorrecao(t dominio.Texto, cfg dominio.Configuracao, tema string, u dominio.Usuario) <-chan struct{} {
	pronto := make(chan struct{})
	s.jobs.Add(1)
	go func() {
		defer s.jobs.Done()
		defer close(pronto)
		s.executarCorrecao(t, cfg, tema, u)
	}()
	return pronto
}

// executarCorrecao espera a vez na fila, pede a correção à IA e grava o resultado.
func (s *Servidor) executarCorrecao(t dominio.Texto, cfg dominio.Configuracao, tema string, u dominio.Usuario) {
	defer s.recuperarCorrecao(t.ID)
	liberar, ok := s.entrarNaFila()
	if !ok {
		s.falharCorrecao(t.ID, "A correção foi interrompida. Tente de novo.")
		return
	}
	defer liberar()

	modelo := s.corretor.IA.Modelo()
	ctx, cancel := context.WithTimeout(s.ctx, s.cfg.CorrecaoTimeout)
	defer cancel()
	inicio := time.Now()
	res, err := s.corretor.Corrigir(ctx, corretor.Pedido{
		Modalidade: t.Modalidade, Texto: t.Conteudo, Tema: tema, Criterios: cfg.Criterios,
		Itens: dominio.ItensDe(t.Modalidade, cfg.PesosConvencionais),
	}, cfg.PesosConvencionais)
	dur := time.Since(inicio).Round(time.Millisecond)
	if err != nil {
		s.log.Warn("correção falhou", "texto", t.ID, "modelo", modelo, "modalidade", t.Modalidade, "duracao", dur.String(), "erro", err)
		s.registrarFalhaDaIA(t.ID, modelo, inicio, err)
		return
	}
	s.gravarCorrecao(t, u, modelo, res, inicio)
}

// entrarNaFila ocupa uma vaga das correções simultâneas. Devolve a função que a libera, ou
// false se o servidor foi encerrado enquanto esperava.
func (s *Servidor) entrarNaFila() (liberar func(), ok bool) {
	select {
	case s.fila <- struct{}{}:
		return func() { <-s.fila }, true
	case <-s.ctx.Done():
		return nil, false
	}
}

// recuperarCorrecao deve ser chamada com defer: transforma um pânico na correção em falha registrada.
func (s *Servidor) recuperarCorrecao(textoID string) {
	if v := recover(); v != nil {
		s.log.Error("pânico na correção", "texto", textoID, "erro", v)
		s.falharCorrecao(textoID, "A correção falhou. Tente de novo em instantes.")
	}
}

// falharCorrecao devolve o texto ao estado anterior, com a mensagem que o professor vai ler.
func (s *Servidor) falharCorrecao(textoID, mensagem string) {
	ctx, cancel := context.WithTimeout(context.Background(), prazoGravacao)
	defer cancel()
	if err := s.st.FalharCorrecao(ctx, textoID, mensagem); err != nil {
		s.log.Error("falha ao registrar erro de correção", "texto", textoID, "erro", err)
	}
}

// registrarFalhaDaIA conta a correção como falha nas métricas e avisa o professor.
func (s *Servidor) registrarFalhaDaIA(textoID, modelo string, inicio time.Time, err error) {
	s.obs.Correcao(modelo, false, time.Since(inicio))
	s.falharCorrecao(textoID, corretor.MensagemProfessor(err))
}

// gravarCorrecao salva o resultado da IA, coloca o texto em revisão e registra a auditoria.
// A métrica de sucesso só conta depois da gravação: se ela falhar, a correção conta como erro.
func (s *Servidor) gravarCorrecao(t dominio.Texto, u dominio.Usuario, modelo string, res corretor.Resultado, inicio time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), prazoGravacao)
	defer cancel()
	dur := time.Since(inicio).Round(time.Millisecond)
	err := s.st.SalvarCorrecao(ctx, t.ID, store.ResultadoCorrecao{
		Motor: dominio.MotorIA, Criterios: res.Criterios, Apontamentos: res.Apontamentos,
		Comentario: res.Comentario, Descartados: res.Descartados, Notas: res.Notas,
	})
	// Texto excluído no meio da correção não é falha da IA: a correção em si deu certo.
	s.obs.Correcao(modelo, err == nil || errors.Is(err, store.ErrNaoEncontrado), time.Since(inicio))
	if errors.Is(err, store.ErrNaoEncontrado) {
		s.log.Info("texto excluído durante a correção", "texto", t.ID)
		return
	}
	if err != nil {
		s.log.Error("falha ao gravar correção", "texto", t.ID, "erro", err)
		s.falharCorrecao(t.ID, "A correção terminou, mas não foi possível gravá-la. Tente de novo.")
		return
	}
	s.log.Info("correção concluída", "texto", t.ID, "modelo", modelo, "apontamentos", len(res.Apontamentos), "descartados", res.Descartados, "duracao", dur.String())
	if err := s.st.Auditar(ctx, &u.ID, "corrigir", "texto", t.ID,
		fmt.Sprintf("motor=%s modelo=%s apontamentos=%d descartados=%d duracao=%s", dominio.MotorIA, modelo, len(res.Apontamentos), res.Descartados, dur)); err != nil {
		s.log.Error("falha ao registrar auditoria", "erro", err)
	}
}

// ---------- revisão do professor ----------

func (s *Servidor) decidir(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	var in struct {
		Decisao         json.RawMessage `json:"decisao"`
		SugestaoFinal   *string         `json:"sugestao_final"`
		ExplicacaoFinal *string         `json:"explicacao_final"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	if len(in.Decisao) == 0 {
		falha(w, http.StatusBadRequest, "decisao_obrigatoria", "Informe a decisão: aceita, recusada, editada ou null para desfazer.")
		return
	}
	textoID, apID := r.PathValue("id"), r.PathValue("aid")
	var dec *dominio.Decisao
	var final, explicacao *string
	if string(in.Decisao) != "null" {
		var d dominio.Decisao
		if err := json.Unmarshal(in.Decisao, &d); err != nil || !d.Valida() {
			falha(w, http.StatusBadRequest, "decisao_invalida", "Use decisao aceita, recusada, editada ou null.")
			return
		}
		dec = &d
		if in.ExplicacaoFinal != nil && d != dominio.DecisaoRecusada {
			if rejeitarSeExceder(w, "explicacao_final", *in.ExplicacaoFinal, maxExplicacaoFinal) {
				return
			}
			t := strings.TrimSpace(*in.ExplicacaoFinal)
			explicacao = &t
		}
		if d == dominio.DecisaoEditada {
			if in.SugestaoFinal == nil {
				falha(w, http.StatusUnprocessableEntity, "sugestao_final_obrigatoria", "Para editar, envie a sua correção em sugestao_final.")
				return
			}
			if rejeitarSeExceder(w, "sugestao_final", *in.SugestaoFinal, maxSugestaoFinal) {
				return
			}
			t, err := s.st.BuscarTexto(r.Context(), textoID, true)
			if err != nil {
				s.falhaStore(w, r, err, "Texto")
				return
			}
			i := slices.IndexFunc(t.Apontamentos, func(a dominio.Apontamento) bool { return a.ID == apID })
			if i < 0 {
				falha(w, http.StatusNotFound, "nao_encontrado", "Apontamento não encontrado.")
				return
			}
			if *in.SugestaoFinal == t.Apontamentos[i].Sugestao {
				// Editar para o mesmo texto da sugestão equivale a aceitar.
				aceita := dominio.DecisaoAceita
				dec = &aceita
			} else {
				final = in.SugestaoFinal
			}
		}
	}
	a, err := s.st.Decidir(r.Context(), textoID, apID, dec, final, explicacao, u.ID)
	if err != nil {
		s.falhaStore(w, r, err, "Apontamento")
		return
	}
	t, err := s.st.BuscarTexto(r.Context(), textoID, false)
	if err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	escrever(w, http.StatusOK, map[string]any{"apontamento": a, "pendentes": t.Pendentes})
}

func (s *Servidor) decidirTodos(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	var in struct {
		Decisao         dominio.Decisao `json:"decisao"`
		ApenasPendentes bool            `json:"apenas_pendentes"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	if in.Decisao != dominio.DecisaoAceita && in.Decisao != dominio.DecisaoRecusada {
		falha(w, http.StatusBadRequest, "decisao_invalida", "Para decidir toda a correção, use aceita ou recusada.")
		return
	}
	id := r.PathValue("id")
	n, err := s.st.DecidirTodos(r.Context(), id, in.Decisao, u.ID, in.ApenasPendentes)
	if err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	s.auditar(r, &u, "decidir_todos", "texto", id, fmt.Sprintf("decisao=%s apontamentos=%d pendentes=%t", in.Decisao, n, in.ApenasPendentes))
	s.responderTexto(w, r, id)
}

func (s *Servidor) comentar(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	var in struct {
		Comentario string `json:"comentario"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	if rejeitarSeExceder(w, "comentario", in.Comentario, maxComentario) {
		return
	}
	if err := s.st.AtualizarComentario(r.Context(), r.PathValue("id"), strings.TrimSpace(in.Comentario)); err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servidor) enviar(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	var in struct {
		Comentario *string `json:"comentario"`
	}
	if !lerJSONOpcional(w, r, &in) {
		return
	}
	if in.Comentario != nil {
		c := strings.TrimSpace(*in.Comentario)
		if rejeitarSeExceder(w, "comentario", c, maxComentario) {
			return
		}
		in.Comentario = &c
	}
	id := r.PathValue("id")
	if err := s.st.Enviar(r.Context(), id, in.Comentario, u.ID); err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	s.auditar(r, &u, "enviar_devolutiva", "texto", id, "")
	s.responderTexto(w, r, id)
}

type itemReescrita struct {
	Criterio   string `json:"criterio"`
	Trecho     string `json:"trecho"`
	Correcao   string `json:"correcao"`
	Explicacao string `json:"explicacao"`
}

// devolutiva devolve o que o estudante recebe: só os apontamentos que o professor validou.
func (s *Servidor) devolutiva(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	t, err := s.st.BuscarTexto(r.Context(), r.PathValue("id"), true)
	if err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	if t.Status != dominio.StatusConcluido {
		falha(w, http.StatusConflict, "devolutiva_nao_enviada", "A devolutiva só fica disponível depois que o professor revisa e envia.")
		return
	}
	escrever(w, http.StatusOK, montarDevolutiva(t))
}

// validarNotas registra as notas do professor por item (competência do ENEM ou critério convencional).
func (s *Servidor) validarNotas(w http.ResponseWriter, r *http.Request, u dominio.Usuario) {
	var in struct {
		Notas []struct {
			Chave    string  `json:"chave"`
			Nota     *int    `json:"nota"`
			Melhorar *string `json:"melhorar"`
			Sugestao *string `json:"sugestao"`
		} `json:"notas"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	if len(in.Notas) == 0 {
		falha(w, http.StatusUnprocessableEntity, "notas_obrigatorias", "Informe ao menos uma nota.")
		return
	}
	notas := map[string]store.ValidacaoNota{}
	partes := make([]string, 0, len(in.Notas))
	for _, n := range in.Notas {
		chave := strings.ToLower(strings.TrimSpace(n.Chave))
		notas[chave] = store.ValidacaoNota{Nota: n.Nota, Melhorar: n.Melhorar, Sugestao: n.Sugestao}
		v := "desfeita"
		if n.Nota != nil {
			v = strconv.Itoa(*n.Nota)
		}
		if n.Melhorar != nil || n.Sugestao != nil {
			v += "+textos"
		}
		partes = append(partes, chave+"="+v)
	}
	id := r.PathValue("id")
	out, err := s.st.ValidarNotas(r.Context(), id, notas, u.ID)
	var invalida store.ErrNotaInvalida
	if errors.As(err, &invalida) {
		falha(w, http.StatusUnprocessableEntity, "nota_invalida", invalida.Error())
		return
	}
	if err != nil {
		s.falhaStore(w, r, err, "Texto")
		return
	}
	s.auditar(r, &u, "validar_notas", "texto", id, strings.Join(partes, " "))
	escrever(w, http.StatusOK, map[string]any{"notas": out})
}

// notaDevolutiva é a nota como chega ao estudante: a justificativa da IA fica só com o professor.
type notaDevolutiva struct {
	Chave      string `json:"chave"`
	Titulo     string `json:"titulo"`
	Nota       int    `json:"nota"`
	NotaMaxima int    `json:"nota_maxima"`
	Melhorar   string `json:"melhorar"`
	Sugestao   string `json:"sugestao"`
}

// montarDevolutiva é o que o estudante recebe: só os apontamentos validados pelo professor.
func montarDevolutiva(t dominio.Texto) map[string]any {
	itens := []itemReescrita{}
	for _, a := range t.Apontamentos {
		if a.Validado() {
			itens = append(itens, itemReescrita{a.Criterio, a.Trecho, a.Correcao(), a.ExplicacaoParaAluno()})
		}
	}
	d := map[string]any{
		"texto_id":        t.ID,
		"aluno_codigo":    t.AlunoCodigo,
		"titulo":          t.Titulo,
		"versao":          t.Versao,
		"enviado_em":      t.EnviadoEm,
		"comentario":      t.ComentarioProfessor,
		"texto_corrigido": dominio.TextoFinal(t.Conteudo, t.Apontamentos),
		"segmentos":       dominio.Segmentar(t.Conteudo, t.Apontamentos),
		"para_reescrita":  itens,
	}
	// Só as notas validadas pelo professor chegam ao estudante.
	if total, maximo, ok := dominio.Total(t.Notas, true); ok {
		notas := make([]notaDevolutiva, 0, len(t.Notas))
		for _, n := range t.Notas {
			notas = append(notas, notaDevolutiva{n.Chave, n.Titulo, *n.NotaProfessor, n.NotaMaxima, n.MelhorarFinal(), n.SugestaoFinal()})
		}
		d["avaliacao"] = map[string]any{
			"modalidade":  dominio.ModalidadeDasNotas(t.Notas),
			"nota":        total,
			"nota_maxima": maximo,
			"notas":       notas,
		}
	}
	return d
}
