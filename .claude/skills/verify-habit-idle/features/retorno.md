# Retorno

Ao voltar ao app depois de mais de 2 h, se a torre avançou, aparece
"Enquanto você estava fora" com andares, moedas, poder, baús, níveis, chefes e
quedas desde a última visita. `Coletar e ver missões` marca a visita e abre Hoje.

## Sub-features

- `retorno-mostrar` abre sozinho ao chegar, com saudação e resumo.
- `retorno-coletar` coletar grava a visita e vai para Hoje.
- `retorno-nao-repete` logo depois de coletar, abrir o app de novo vai direto para Hoje.
- `retorno-registro` link `Ver o registro da torre` abre `#/torre` e marca a visita, como coletar.

## How to get to it (user POV)

- Abrir o app (ou voltar à aba) depois de mais de 2 h fora com o jogo começado.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo` (o seed deixa a última visita 10 h atrás), `doctor` SAUDÁVEL, browser ainda não aberto neste run.

- **Chegar.** `sh $V api state > "$EVIDENCE/retorno/00-state.json"` (guarde `lastSeen`). `sh $V ab open "$URL"` e `sh $V ab wait --text "Enquanto você estava fora"`; `sh $V ab get url` termina em `#/retorno`. Há `Coletar e ver missões` e `Ver o registro da torre`. `sh $V snap retorno/01-resumo` e `sh $V shot retorno/01-resumo`.
- **Coletar.** `sh $V ab find role button click --name "Coletar e ver missões"` e `sh $V ab wait --text "Missões de hoje"`.
- **Efeito gravado.** `sh $V api state > "$EVIDENCE/retorno/02-state.json"`: `lastSeen` agora é de poucos segundos atrás.
- **Não repete.** `sh $V ab open "$URL"` de novo: vai para Hoje (`#/`), não para o Retorno. `sh $V snap retorno/03-reaberto`.
- **Registro.** Precisa de um Retorno ainda não coletado: `sh $V stop`, `sh $V launch --demo`, `open`, e `sh $V ab find role link click --name "Ver o registro da torre"`. URL `#/torre`, com o link do chefe (`CHEFE 10 ... pede 440 de poder`). `sh $V api state` mostra `lastSeen` de poucos segundos atrás; abrir o app de novo vai para Hoje.

## Gotchas

- Só aparece com jogo começado, mais de 2 h desde `lastSeen` e algo no registro desde então; banco vazio nunca mostra. Quem decide é o motor: `sh $V api state` traz `away.show` e o resumo (`floors`, `coins`, `items`...).
- Sem `--demo` não há como chegar aqui sem esperar 2 h: relate a pré-condição que faltou em vez de forjar `lastSeen` pela API.
- Qualquer `open` já consome a visita (o app chama `PUT /api/seen` ao chegar quando não mostra o Retorno).
