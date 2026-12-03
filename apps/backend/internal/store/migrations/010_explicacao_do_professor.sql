-- O professor pode reescrever a explicação de um apontamento antes de ela ir ao aluno (03/12/2026).
-- NULL: vale a explicação da IA.
ALTER TABLE apontamentos ADD COLUMN explicacao_final TEXT;
