-- O aluno não usa o sistema (sem código de acesso nem envio pelo aluno), a
-- turma deixou de ser registrada e as redações de exemplo saíram (03/12/2026).
DELETE FROM textos WHERE exemplo = 1;
DROP TABLE IF EXISTS codigos_acesso;
DROP INDEX IF EXISTS idx_textos_turma;
ALTER TABLE textos DROP COLUMN turma;
ALTER TABLE textos DROP COLUMN origem_envio;
ALTER TABLE textos DROP COLUMN exemplo;
ALTER TABLE propostas DROP COLUMN turmas;
