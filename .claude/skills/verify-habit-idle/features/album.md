# Coleção

A aba Coleção mostra a Pokédex (de 1025), as últimas 9 cartas em 3 colunas,
os sets começados com anel de progresso e, num `details`, todos os outros sets.
Tocar num set abre o set inteiro: as cartas que o jogador tem e bolsos vazios
com o número das que faltam.

## Sub-features

- `album-pokedex` número e barra da Pokédex.
- `album-recentes` `Últimas cartas`, 3 colunas.
- `album-sets` `Sets começados`, cada link `<p>% <set> <tem> de <total>`.
- `album-set` `#/album?set=<id>` mostra o set em ordem de número (`×n` nas repetidas, `#<número>` nos bolsos vazios).
- `album-vazio` sem cartas: `Nenhuma carta ainda`.

## How to get to it (user POV)

- Aba `Coleção` na barra `Principal`.
- Tocar na vitrine da Pokédex em Hoje.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo` e a Virada guardada (ver `virada.md`).

- **Abrir.** `sh $V ab find role link click --name "Coleção"` e `sh $V ab wait --text "Sets começados"`. `sh $V snap album/01`.
- **Conferir.** `sh $V api collection > "$EVIDENCE/album/02-collection.json"`: os sets com `have` > 0 são os links da lista.
- **Set.** Clique no primeiro link de set; a URL vira `#/album?set=<id>` e aparecem as imagens das cartas. `sh $V shot album/03-set`.

## Gotchas

- São ~150 sets: os sem carta ficam fechados em `Todos os sets`.
- `find role link --name "Coleção"` também casa com a vitrine do Hoje (`Coleção: ...`); clique pelo ref da barra `Principal` no snapshot.
