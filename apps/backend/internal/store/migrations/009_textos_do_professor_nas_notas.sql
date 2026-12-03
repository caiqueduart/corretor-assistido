-- O professor revisa o "a melhorar" e a sugestão de cada nota antes de irem ao aluno (03/12/2026).
-- NULL: ainda não revisado; vale o texto da IA.
ALTER TABLE notas ADD COLUMN melhorar_professor TEXT;
ALTER TABLE notas ADD COLUMN sugestao_professor TEXT;
