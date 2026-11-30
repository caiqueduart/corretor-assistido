-- Duas modalidades de correção: ENEM (5 competências, 0 a 200, total até 1000) e
-- convencional (critérios próprios, 0 a 10, média ponderada). A proposta escolhe a modalidade;
-- redações avulsas usam a convencional.
ALTER TABLE propostas ADD COLUMN modalidade TEXT NOT NULL DEFAULT 'convencional' CHECK (modalidade IN ('enem', 'convencional'));
UPDATE propostas SET modalidade = 'enem' WHERE enem = 1;

-- Notas por critério das duas modalidades: a IA sugere, o professor valida.
CREATE TABLE notas (
  texto_id        TEXT NOT NULL REFERENCES textos(id) ON DELETE CASCADE,
  chave           TEXT NOT NULL,              -- c1..c5 (ENEM) ou o critério convencional
  ordem           INTEGER NOT NULL,
  peso            INTEGER NOT NULL DEFAULT 1, -- peso na média (convencional)
  nota_maxima     INTEGER NOT NULL,           -- 200 (ENEM) ou 10 (convencional)
  nota_ia         INTEGER NOT NULL,
  justificativa   TEXT NOT NULL DEFAULT '',
  melhorar        TEXT NOT NULL DEFAULT '',   -- erros e pontos a melhorar
  sugestao        TEXT NOT NULL DEFAULT '',   -- sugestão de melhoria
  nota_professor  INTEGER,
  decidido_por    TEXT REFERENCES usuarios(id) ON DELETE SET NULL,
  decidido_em     INTEGER,
  PRIMARY KEY (texto_id, chave),
  CHECK (nota_ia BETWEEN 0 AND nota_maxima),
  CHECK (nota_professor IS NULL OR nota_professor BETWEEN 0 AND nota_maxima)
);
INSERT INTO notas (texto_id, chave, ordem, peso, nota_maxima, nota_ia, justificativa, nota_professor, decidido_por, decidido_em)
  SELECT texto_id, 'c' || competencia, competencia, 1, 200, nota_ia, justificativa, nota_professor, decidido_por, decidido_em FROM notas_enem;
DROP TABLE notas_enem;

-- Parâmetros das modalidades, definidos pelo admin.
ALTER TABLE configuracao ADD COLUMN modalidade_padrao TEXT NOT NULL DEFAULT 'enem' CHECK (modalidade_padrao IN ('enem', 'convencional'));
ALTER TABLE configuracao ADD COLUMN pesos_convencionais TEXT NOT NULL DEFAULT '{"gramatica":1,"coesao":1,"coerencia":1,"argumentacao":1,"estrutura":1,"clareza":1}';
