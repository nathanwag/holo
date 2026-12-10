# Virada

Ao abrir o app depois de uma ou mais viradas, ele mostra o que cada dia (e cada
domingo) fez com a coleção: carta ganha (com a imagem grande), carta perdida
(cinza, com o motivo) ou falha sem carta para perder. `Guardar no álbum` marca
tudo como visto e volta para Hoje.

## Sub-features

- `virada-ganhou` card `GANHOU` com nome, faixa (comum… especial) e o dia.
- `virada-perdeu` card `DIA INCOMPLETO` ou `META DA SEMANA NÃO BATIDA` com `Perdeu <carta>`.
- `virada-repetidas` `3 REPETIDAS VIRARAM PACOTE` quando uma carta passa de 3 repetidas.
- `virada-guardar` `Guardar no álbum` zera `unseen`; a próxima abertura vai direto para Hoje.

## How to get to it (user POV)

- Abrir o app com viradas não vistas (vai sozinho para `#/virada`).
- Botão `Ver a virada (n)` em Hoje.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`: a coleção começa no primeiro dia do seed, então a primeira abertura resolve uns 20 dias.

- **Abrir.** `sh $V ab open "$URL"` e `sh $V ab wait --text "Guardar no álbum"`; `get url` termina em `#/virada`. `sh $V shot virada/01`.
- **Conferir com a API.** `sh $V api state > "$EVIDENCE/virada/02-state.json"`: cada item de `unseen` é um card na tela (`delta` 1 ganhou, −1 perdeu, 0 falha sem carta).
- **Guardar.** `sh $V ab find role button click --name "Guardar no álbum"`, `sh $V ab wait --text "POKÉDEX"`; `sh $V api state` tem `unseen` vazio.

## Gotchas

- As imagens vêm do TCGdex na primeira vez (precisa de rede); sem rede o card aparece sem imagem, com o nome no `alt`.
- O resultado de cada dia é gravado na primeira abertura depois da virada e não muda mais.
