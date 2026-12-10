-- Viradas resolvidas: cada carta ganha ou perdida, gravada no dia em que
-- virou (o catálogo pode mudar; o que já saiu não).
CREATE TABLE pull (
  id INTEGER PRIMARY KEY,
  day TEXT NOT NULL,
  kind TEXT NOT NULL,               -- day | week | dup
  card TEXT NOT NULL DEFAULT '',    -- '' = falha com a coleção vazia
  delta INTEGER NOT NULL,           -- +1 ganhou, negativo perdeu cópias
  seen INTEGER NOT NULL DEFAULT 0
);
