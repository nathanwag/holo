# Hoje

A tela inicial mostra a vitrine da Pokédex (Pokémon na coleção, cartas,
quanto falta para a carta do dia e o leque das 3 últimas cartas), a pílula da
sequência, o botão da Virada quando há novidade, os hábitos do dia em blocos e
os semanais com anel. Marcar um hábito só grava o check: a carta sai na virada.

## Sub-features

- `hoje-marcar` marca um hábito: o bloco fica limão, vira `Desmarcar <hábito>` e diz `feito`; a vitrine diz quanto falta.
- `hoje-desmarcar` desmarca: volta e uma linha `done:false` entra no histórico.
- `hoje-semana` semanais aparecem em `Na semana` com anel `x/y` e `mais n até domingo`; tocar marca hoje.
- `hoje-vazio` sem hábito diário, a lista convida a criar um.

## How to get to it (user POV)

- Abrir o app (depois de guardar a Virada, se ela aparecer).
- Aba `Hoje` na barra `Principal`.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`, `doctor` SAUDÁVEL. O seed tem 6 hábitos (4 diários, 1 em dias fixos, `Correr` 2x por semana).

- **Abrir.** `sh $V ab open "$URL"`; cai na Virada: `sh $V ab find role button click --name "Guardar na coleção"`, `sh $V ab wait --text "Últimas cartas"`, `sh $V ab find role link click --name "Hoje"` e `sh $V ab wait --text "Todo dia"`.
- **Antes.** `sh $V snap hoje/01-antes` e `sh $V shot hoje/01-antes`. O link da vitrine se chama `Coleção: <n> de 1025 na Pokédex, <c> cartas`.
- **Marcar.** `sh $V ab find role button click --name "Marcar Meditar"` e `sh $V ab wait '[aria-label="Desmarcar Meditar"]'`.
- **Efeito gravado.** `sh $V api backup > "$EVIDENCE/hoje/02-backup.json"`: o último item de `checks` é Meditar, `day` de hoje, `done: true`. `sh $V api state` tem `done` uma unidade maior e nenhuma carta nova (a carta só sai na virada).
- **Desmarcar.** `sh $V ab find role button click --name "Desmarcar Meditar"`, espere `[aria-label="Marcar Meditar"]`; o backup ganha outra linha `done: false`.

## Gotchas

- Logo depois de voltar para Hoje a tela redesenha: espere `Todo dia` e re-snapshot antes do primeiro clique, senão ele se perde.
- Dia é contado a partir da virada (06:00, America/Sao_Paulo): de madrugada "hoje" ainda é o dia anterior.
- Marcar um dia que já virou não muda a coleção (fica só no histórico).
