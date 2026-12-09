# Primeira vez: escolher herói

Num banco novo o app abre em "Escolha seu herói" com os cinco heróis. O
escolhido começa a torre sozinho e o app vai para Missões de hoje.

## Sub-features

- `inicio-escolher` marcar um herói muda o botão para `Começar com <nome>`.
- `inicio-comecar` começar grava o evento `start` e abre Hoje no andar 1.
- `inicio-redireciona` com jogo começado, `#/inicio` volta para Hoje; sem jogo, `#/` vai para `#/inicio`.

## How to get to it (user POV)

- Abrir o app pela primeira vez (banco vazio).
- Depois de `Recomeçar a torre do zero` em Ajustes.

## Driving it with agent-browser

Preconditions:

- `sh $V launch` (sem `--demo`), `doctor` SAUDÁVEL.

- **Abrir.** `sh $V ab open "$URL"` e `sh $V ab wait --text "Escolha seu herói"`. `sh $V ab get url` termina em `#/inicio`; há botões começando por `Oren`, `Kael`, `Brom`, `Rasko`, `Lyra` e `Começar com Kael`. `sh $V snap inicio/01-escolha`.
- **Escolher.** `sh $V ab find role button click --name "Rasko VEL"`. `sh $V ab get attr '[data-id="rasko"]' aria-pressed` dá `true` e o botão final vira `Começar com Rasko`.
- **Começar.** `sh $V ab find role button click --name "Começar com Rasko"` e `sh $V ab wait --text "Missões de hoje"`. Aparecem `ANDAR 1`, `CHEFE 10` e o card `Rasko Nv 1`. `sh $V snap inicio/02-hoje` e `sh $V shot inicio/02-hoje`.
- **Efeito gravado.** `sh $V api backup > "$EVIDENCE/inicio/03-backup.json"`: `events` tem um `start` com `{"hero":"rasko"}`; `sh $V api state` tem `game.started` true.
- **Redireciona.** `sh $V ab open "${URL}#/inicio"` e `sh $V ab wait --text "Missões de hoje"`: `get url` termina em `#/`.

## Gotchas

- `--name "Rasko"` sozinho pega o card do herói, e `--name "Kael"` pode pegar `Começar com Kael`: use `"Rasko VEL"` ou o nome inteiro.
- A escolha fica em memória da página; recarregar volta para Kael.
- O seed `demo` já começou o jogo: este roteiro exige `launch` sem `--demo`.
