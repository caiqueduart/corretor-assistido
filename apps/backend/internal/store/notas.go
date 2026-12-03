package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"corretor-textual/internal/dominio"
)

const colsNota = `chave, peso, nota_maxima, nota_ia, justificativa, melhorar, sugestao, nota_professor, melhorar_professor, sugestao_professor, decidido_por, decidido_em`

func scanNota(r interface{ Scan(...any) error }, prefixo ...any) (dominio.Nota, error) {
	var n dominio.Nota
	var prof, quando sql.NullInt64
	var por, melhorar, sugestao sql.NullString
	dest := append(prefixo, &n.Chave, &n.Peso, &n.NotaMaxima, &n.NotaIA, &n.Justificativa, &n.Melhorar, &n.Sugestao, &prof, &melhorar, &sugestao, &por, &quando)
	if err := r.Scan(dest...); err != nil {
		return n, err
	}
	n.Titulo = dominio.TituloItem(n.Chave)
	if prof.Valid {
		v := int(prof.Int64)
		n.NotaProfessor = &v
	}
	n.MelhorarProfessor = strNula(melhorar)
	n.SugestaoProfessor = strNula(sugestao)
	n.DecididoPor = strNula(por)
	n.DecididoEm = deMsNulo(quando)
	return n, nil
}

func (s *Store) listarNotas(ctx context.Context, q consultor, textoID string) ([]dominio.Nota, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+colsNota+` FROM notas WHERE texto_id = ? ORDER BY ordem`, textoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []dominio.Nota
	for rows.Next() {
		n, err := scanNota(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// gravarNotas troca as notas do texto. Na correção as notas chegam sem validação,
// então uma nova correção descarta as validações anteriores.
func gravarNotas(ctx context.Context, ex execer, textoID string, notas []dominio.Nota) error {
	if _, err := ex.ExecContext(ctx, `DELETE FROM notas WHERE texto_id = ?`, textoID); err != nil {
		return err
	}
	for i, n := range notas {
		var prof, quando any
		if n.NotaProfessor != nil {
			prof = *n.NotaProfessor
		}
		if n.DecididoEm != nil {
			quando = ms(*n.DecididoEm)
		}
		if _, err := ex.ExecContext(ctx, `INSERT INTO notas (texto_id, chave, ordem, peso, nota_maxima, nota_ia, justificativa, melhorar, sugestao, nota_professor, decidido_por, decidido_em)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, textoID, n.Chave, i+1, max(n.Peso, 1), n.NotaMaxima, n.NotaIA, n.Justificativa, n.Melhorar, n.Sugestao,
			prof, nulo(n.DecididoPor), quando); err != nil {
			return err
		}
	}
	return nil
}

// ValidacaoNota é o que o professor decide num item: a nota e, se quiser, a sua versão
// do "a melhorar" e da sugestão. Nota nil desfaz a validação (os textos ficam).
// Texto nil mantém o que já havia (o do professor ou, se não houver, o da IA).
type ValidacaoNota struct {
	Nota     *int
	Melhorar *string
	Sugestao *string
}

// ValidarNotas registra a decisão do professor por item (chave).
func (s *Store) ValidarNotas(ctx context.Context, textoID string, notas map[string]ValidacaoNota, usuarioID string) ([]dominio.Nota, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := exigirRevisao(ctx, tx, textoID); err != nil {
		return nil, err
	}
	atuais, err := s.listarNotas(ctx, tx, textoID)
	if err != nil {
		return nil, err
	}
	if len(atuais) == 0 {
		return nil, ErrConflito{"Esta redação ainda não tem notas sugeridas. Peça uma nova correção."}
	}
	mod := dominio.ModalidadeDasNotas(atuais)
	existe := map[string]bool{}
	for _, n := range atuais {
		existe[n.Chave] = true
	}
	agora := ms(time.Now())
	for chave, v := range notas {
		if !existe[chave] {
			return nil, ErrConflito{fmt.Sprintf("A redação não tem nota para %q.", chave)}
		}
		if v.Nota != nil && !dominio.NotaValida(mod, *v.Nota) {
			return nil, ErrNotaInvalida{Modalidade: mod}
		}
		if v.Nota == nil {
			_, err = tx.ExecContext(ctx, `UPDATE notas SET nota_professor = NULL, decidido_por = NULL, decidido_em = NULL WHERE texto_id = ? AND chave = ?`, textoID, chave)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE notas SET nota_professor = ?, decidido_por = ?, decidido_em = ? WHERE texto_id = ? AND chave = ?`, *v.Nota, usuarioID, agora, textoID, chave)
		}
		if err == nil && v.Melhorar != nil {
			_, err = tx.ExecContext(ctx, `UPDATE notas SET melhorar_professor = ? WHERE texto_id = ? AND chave = ?`, strings.TrimSpace(*v.Melhorar), textoID, chave)
		}
		if err == nil && v.Sugestao != nil {
			_, err = tx.ExecContext(ctx, `UPDATE notas SET sugestao_professor = ? WHERE texto_id = ? AND chave = ?`, strings.TrimSpace(*v.Sugestao), textoID, chave)
		}
		if err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE textos SET atualizado_em = ? WHERE id = ?`, agora, textoID); err != nil {
		return nil, err
	}
	out, err := s.listarNotas(ctx, tx, textoID)
	if err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// ErrNotaInvalida: a nota não está na escala da modalidade.
type ErrNotaInvalida struct{ Modalidade string }

func (e ErrNotaInvalida) Error() string {
	if e.Modalidade == dominio.ModalidadeEnem {
		return "Use uma das notas oficiais do ENEM: 0, 40, 80, 120, 160 ou 200."
	}
	return "Use uma nota inteira de 0 a 10."
}
