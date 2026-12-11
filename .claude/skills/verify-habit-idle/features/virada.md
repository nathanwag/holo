# Virada

Ao abrir o app depois de uma ou mais viradas, ele mostra o que cada dia (e cada
domingo) fez com a coleção: carta ganha (começa virada, com DIA/SEMANA/REPETIDAS no verso, e abre no toque), carta perdida
(cinza, com o motivo) ou falha sem carta para perder. `Guardar na coleção` marca
tudo como visto e vai para a Coleção.

## Sub-features

- `virada-ganhou` `<n> cartas novas`; cada carta é o botão `Abrir carta: dia DD/MM` e, aberta, a legenda vira `<nome> · <faixa>`. A da semana e as ultra raras têm borda holo.
- `virada-perdeu` aviso `−1 <carta>` (cinza) com `O dia DD/MM ficou incompleto` ou `A meta da semana até DD/MM não bateu`; sem carta, `Nada para perder`.
- `virada-repetidas` `3 repetidas de <carta> viraram um pacote` e a carta nova com verso REPETIDAS.
- `virada-guardar` `Guardar na coleção` zera `unseen`; a próxima abertura vai direto para Hoje.

## How to get to it (user POV)

- Abrir o app com viradas não vistas (vai sozinho para `#/virada`).
- Botão `Ver a virada` em Hoje.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`: a coleção começa no primeiro dia do seed, então a primeira abertura resolve uns 20 dias.

- **Abrir.** `sh $V ab open "$URL"` e `sh $V ab wait --text "Guardar na coleção"`; `get url` termina em `#/virada`. `sh $V shot virada/01`.
- **Conferir com a API.** `sh $V api state > "$EVIDENCE/virada/02-state.json"`: cada `unseen` com `delta` 1 é uma carta para abrir; −1 é um aviso de perda; 0 é falha sem carta.
- **Abrir uma.** `sh $V ab find role button click --name "Abrir carta"`: a primeira vira (`aria-pressed` true) e a legenda mostra o nome.
- **Guardar.** `sh $V ab find role button click --name "Guardar na coleção"`, `sh $V ab wait --text "Últimas cartas"`; `sh $V api state` tem `unseen` vazio.

## Gotchas

- As imagens vêm do TCGdex na primeira vez (precisa de rede); sem rede o card aparece sem imagem, com o nome no `alt`.
- O resultado de cada dia é gravado na primeira abertura depois da virada e não muda mais.
