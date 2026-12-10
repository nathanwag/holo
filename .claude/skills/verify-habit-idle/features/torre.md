# Torre e chefe

A aba Torre mostra o andar atual, os chefes vencidos, o fôlego, os andares
(o atual com o inimigo em que o esquadrão está, o de cima como `?` ou como o
chefe) e o registro dos últimos acontecimentos. A tela do chefe compara o
poder com o recomendado e deixa desafiar uma vez por dia.

## Sub-features

- `torre-resumo` andar atual, chefes vencidos, fôlego e estado do andar (`Caminhando`, `Lutando`, `Descansando`, `Parado aqui`, `Treinando aqui`).
- `torre-registro` as 5 últimas linhas do registro (andar, nível, chefe, recrutado, queda).
- `chefe-ver` a tela do chefe: poder × recomendado, recompensa, baú, "Libera um herói novo" até o andar 40.
- `chefe-desafiar` `Desafiar agora` grava o desafio; vencendo, o andar passa do chefe e libera um recrutamento.
- `chefe-sem-desafio` sem desafio disponível, a tela explica por quê (volte amanhã, ou a luta começa sozinha no andar do chefe).

## How to get to it (user POV)

- Aba `Torre` na barra `Principal`.
- `ANDAR <n>` no topo da cena em Hoje abre a Torre; `CHEFE <n>` abre o chefe.
- Na Torre, o link do chefe na lista `Andares` (quando ele é o próximo andar).
- `Ver o registro da torre` no Retorno.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`, `doctor` SAUDÁVEL, Retorno coletado (ver `retorno.md`). O seed fica no andar 9, `Treinando aqui`, com Kael (poder 1.160) e o chefe 10 pedindo 440: `api state` tem `game.canFight` true.

- **Torre.** `sh $V ab find role link click --name "Torre"` e `sh $V ab wait --text "andar atual"`. Mostra `9` andar atual, `0` chefes vencidos, a lista `Andares` com o link `CHEFE 10 Zumbi colosso pede 440 de poder · você tem 1.160 ›`, o andar 9 com `inimigo 1 de 12` e o card `Registro`. `sh $V snap torre/01-torre` e `sh $V shot torre/01-torre`.
- **Chefe.** `sh $V ab find role link click --name "CHEFE 10 Zumbi colosso"` e `sh $V ab wait --text "Desafiar agora"`. URL `#/chefe`, título `Andar 10`, botões `Desafiar agora` e `Fortalecer heróis`. `sh $V snap torre/02-chefe`.
- **Desafiar.** `sh $V ab find role button click --name "Desafiar agora"`. A tela passa a ser o chefe do `Andar 20` (pede 1.480) com `A luta começa sozinha quando o esquadrão chegar no andar 20.` `sh $V shot torre/03-resultado`.
- **Efeito gravado.** `sh $V api backup`: último evento `challenge`. `sh $V api state`: `game.floor` 11, `beaten` 1, `nextBoss` 20, `recruits` 1, moedas +250, e `game.recent` com `{"kind":"boss","floor":10,"win":true}` entre as primeiras linhas.
- **Torre depois.** `sh $V ab open "${URL}#/torre"`: `11` andar atual, `1` chefes vencidos, `Próximo andar` com `?` e no registro `venceu o chefe do andar 10`. `sh $V snap torre/04-depois`.

## Gotchas

- Vencer o chefe não mostra `Vitória!`: a tela já recarrega no chefe seguinte (andar 20). Prove a vitória pelo `api state` e pelo registro da Torre.
- Um desafio por dia: no mesmo banco, um segundo `Desafiar agora` não aparece. Para repetir, `stop` + `launch --demo`.
- A Torre redesenha a cada 30 s e o estado do andar muda com o fôlego; re-snapshot antes de usar refs.
