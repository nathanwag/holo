# Estado

Atualizado: 2026-12-10 por Claude Code

## Em andamento
Nada em código. Duas rodadas de revisão de arquitetura (skill
`improve-codebase-architecture`) aplicadas e no ar no servidor: commits de
`1b3da21` a `2ddf25f`. O que virou regra já está no `AGENTS.md` (Motor, API)
e em `docs/ARQUITETURA.md`.

## Tentado e descartado
- Juntar a luta comum (`tick`) e a do chefe (`Fight`): mudaria o progresso já
  salvo, porque tudo é recalculado (registrado no `AGENTS.md`).
- Separar o estado da simulação dos campos de tela (`finish`): só o
  `/api/state` usa esses campos; separar só mudaria código de lugar.

## Próximo passo
Nenhum obrigatório. Sobras pequenas da revisão, se o usuário quiser:
- `web/js/ui.js` `EFFORTS` copia os esforços válidos de `core.Draft.Clean`
  (60/120/180); poderiam ir no `rules` do `/api/state`.
- Textos com número fixo no JS: "+1h e um baú" (`today.js`, é `DayBonus`) e
  "de 1h a 3h" (`retorno.js`).
- Não há teste de JS; a regra que restava só no JS (Retorno) foi para o Go.
Como verificar: `go test ./...` → tudo `ok`.

## Esperando o usuário
- Formulário oferece 1–6 vezes por semana (`habit-form.js`) e o servidor aceita
  1–7. Manter assim (7x é quase "todo dia") ou oferecer 7x?
