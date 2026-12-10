# Hoje

A tela inicial mostra o bloco da Pokédex (Pokémon na coleção, cartas,
sequência e a última carta), o botão da Virada quando há novidade, os hábitos
do dia e os da semana. Marcar um hábito só grava o check: a carta sai na virada.

## Sub-features

- `hoje-marcar` marca um hábito: o botão vira `Desmarcar`, o contador `n/m` de DO DIA sobe.
- `hoje-desmarcar` desmarca: volta e uma linha `done:false` entra no histórico.
- `hoje-semana` semanais aparecem em DA SEMANA com `x/y nesta semana`.
- `hoje-vazio` sem hábito diário, a lista convida a criar um.

## How to get to it (user POV)

- Abrir o app (depois de guardar a Virada, se ela aparecer).
- Aba `Hoje` na barra `Principal`.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`, `doctor` SAUDÁVEL. O seed tem 6 hábitos (4 diários, 1 em dias fixos, `Correr` 2x por semana).

- **Abrir.** `sh $V ab open "$URL"`; cai na Virada: `sh $V ab find role button click --name "Guardar no álbum"` e `sh $V ab wait --text "POKÉDEX"`.
- **Antes.** `sh $V snap hoje/01-antes` e `sh $V shot hoje/01-antes`. O link do bloco diz `POKÉDEX <n> / 1025 <c> cartas · sequência de <s> dias`.
- **Marcar.** `sh $V ab find role button click --name "Marcar Meditar"` e `sh $V ab wait '[aria-label="Desmarcar Meditar"]'`.
- **Efeito gravado.** `sh $V api backup > "$EVIDENCE/hoje/02-backup.json"`: o último item de `checks` é Meditar, `day` de hoje, `done: true`. `sh $V api state` tem `done` uma unidade maior e nenhuma carta nova (a carta só sai na virada).
- **Desmarcar.** `sh $V ab find role button click --name "Desmarcar Meditar"`, espere `[aria-label="Marcar Meditar"]`; o backup ganha outra linha `done: false`.

## Gotchas

- Logo depois de `Guardar no álbum` a tela redesenha: espere `POKÉDEX` e re-snapshot antes do primeiro clique, senão ele se perde.
- Dia é contado a partir da virada (06:00, America/Sao_Paulo): de madrugada "hoje" ainda é o dia anterior.
- Marcar um dia que já virou não muda a coleção (fica só no histórico).
