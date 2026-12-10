-- O jogo de torre saiu: hábitos viram cartas. Esforço e escolhas do jogador não existem mais.
DROP TABLE event;
ALTER TABLE habit DROP COLUMN effort;
