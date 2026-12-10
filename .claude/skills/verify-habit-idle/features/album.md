# Álbum

A aba Álbum mostra a Pokédex (de 1025), os sets começados com barra de
progresso e, num `details`, todos os outros sets. Tocar num set abre as cartas
que o jogador tem dele.

## Sub-features

- `album-pokedex` número e barra da Pokédex.
- `album-sets` `SETS COMEÇADOS` com `<set> <tem>/<total>`.
- `album-set` `#/album?set=<id>` mostra as cartas do set (`×n` nas repetidas).
- `album-vazio` sem cartas: `Nenhuma carta ainda`.

## How to get to it (user POV)

- Aba `Álbum` na barra `Principal`.
- Tocar no bloco da Pokédex em Hoje.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo` e a Virada guardada (ver `virada.md`).

- **Abrir.** `sh $V ab find role link click --name "Álbum"` e `sh $V ab wait --text "SETS COMEÇADOS"`. `sh $V snap album/01`.
- **Conferir.** `sh $V api collection > "$EVIDENCE/album/02-collection.json"`: os sets com `have` > 0 são os links da lista.
- **Set.** Clique no primeiro link de set; a URL vira `#/album?set=<id>` e aparecem as imagens das cartas. `sh $V shot album/03-set`.

## Gotchas

- São ~150 sets: os sem carta ficam fechados em `TODOS OS SETS`.
