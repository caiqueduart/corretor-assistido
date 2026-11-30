-- Competências do ENEM: a proposta decide se as redações recebem notas por competência.
-- Dissertativo-argumentativo já nasce com a avaliação ligada.
ALTER TABLE propostas ADD COLUMN enem INTEGER NOT NULL DEFAULT 0;
UPDATE propostas SET enem = 1 WHERE genero = 'Dissertativo-argumentativo';

-- A IA sugere a nota de cada competência; o professor valida (a nota final é a dele).
CREATE TABLE notas_enem (
  texto_id        TEXT NOT NULL REFERENCES textos(id) ON DELETE CASCADE,
  competencia     INTEGER NOT NULL CHECK (competencia BETWEEN 1 AND 5),
  nota_ia         INTEGER NOT NULL CHECK (nota_ia IN (0, 40, 80, 120, 160, 200)),
  justificativa   TEXT NOT NULL DEFAULT '',
  nota_professor  INTEGER CHECK (nota_professor IN (0, 40, 80, 120, 160, 200)),
  decidido_por    TEXT REFERENCES usuarios(id) ON DELETE SET NULL,
  decidido_em     INTEGER,
  PRIMARY KEY (texto_id, competencia)
);
