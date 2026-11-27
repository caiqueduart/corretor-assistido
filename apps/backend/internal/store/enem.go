package store

import (
	"context"
	"database/sql"
	"fmt"

	"corretor-textual/internal/dominio"
)

const colsNotaEnem = `competencia, nota_ia, justificativa, nota_professor, decidido_por, decidido_em`

func scanNotaEnem(r interface{ Scan(...any) error }, prefixo ...any) (dominio.NotaEnem, error) {
	var n dominio.NotaEnem
	var prof, quando sql.NullInt64
	var por sql.NullString
	dest := append(prefixo, &n.Competencia, &n.NotaIA, &n.Justificativa, &prof, &por, &quando)
	if err := r.Scan(dest...); err != nil {
		return n, err
	}
	if prof.Valid {
		v := int(prof.Int64)
		n.NotaProfessor = &v
	}
	n.DecididoPor = strNula(por)
	n.DecididoEm = deMsNulo(quando)
	return n, nil
}

func (s *Store) listarNotasEnem(ctx context.Context, q consultor, textoID string) ([]dominio.NotaEnem, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+colsNotaEnem+` FROM notas_enem WHERE texto_id = ? ORDER BY competencia`, textoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []dominio.NotaEnem
	for rows.Next() {
		n, err := scanNotaEnem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// gravarNotasEnem troca as notas do texto. Na correção as notas chegam sem validação,
// então uma nova correção descarta as validações anteriores.
func gravarNotasEnem(ctx context.Context, ex execer, textoID string, notas []dominio.NotaEnem) error {
	if _, err := ex.ExecContext(ctx, `DELETE FROM notas_enem WHERE texto_id = ?`, textoID); err != nil {
		return err
	}
	for _, n := range notas {
		var prof, quando any
		if n.NotaProfessor != nil {
			prof = *n.NotaProfessor
		}
		if n.DecididoEm != nil {
			quando = ms(*n.DecididoEm)
		}
		if _, err := ex.ExecContext(ctx, `INSERT INTO notas_enem (texto_id, competencia, nota_ia, justificativa, nota_professor, decidido_por, decidido_em)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, textoID, n.Competencia, n.NotaIA, n.Justificativa, prof, nulo(n.DecididoPor), quando); err != nil {
			return err
		}
	}
	return nil
}

// ValidarNotasEnem registra a nota do professor por competência. Nota nil desfaz a validação.
func (s *Store) ValidarNotasEnem(ctx context.Context, textoID string, notas map[int]*int, usuarioID string) ([]dominio.NotaEnem, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := exigirRevisao(ctx, tx, textoID); err != nil {
		return nil, err
	}
	agora := ms(s.now())
	for comp, nota := range notas {
		var res sql.Result
		if nota == nil {
			res, err = tx.ExecContext(ctx, `UPDATE notas_enem SET nota_professor = NULL, decidido_por = NULL, decidido_em = NULL WHERE texto_id = ? AND competencia = ?`, textoID, comp)
		} else {
			res, err = tx.ExecContext(ctx, `UPDATE notas_enem SET nota_professor = ?, decidido_por = ?, decidido_em = ? WHERE texto_id = ? AND competencia = ?`, *nota, usuarioID, agora, textoID, comp)
		}
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, ErrConflito{fmt.Sprintf("A redação não tem nota sugerida para a competência %d. Corrija de novo com a avaliação do ENEM ligada.", comp)}
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE textos SET atualizado_em = ? WHERE id = ?`, agora, textoID); err != nil {
		return nil, err
	}
	out, err := s.listarNotasEnem(ctx, tx, textoID)
	if err != nil {
		return nil, err
	}
	return out, tx.Commit()
}
