# Estado

Atualizado: 2026-12-10 por Claude Code

## Em andamento
Rasko virou coleção de cartas de Pokémon (regras fechadas com o usuário em
10/12/2026, agora em `docs/regras.md` e `AGENTS.md`). Tudo no branch `cartas`,
sem push e sem deploy. Visual B · Vitrine aplicado (decisão no `DESIGN.md`):
Hoje, Virada, Coleção, Hábitos e Ajustes; sprites e fontes da torre removidos.

## Esperando o usuário
- Ver o visual B rodando e aprovar (ou pedir ajustes). Depois: merge no `main`
  e `sh scripts/deploy.sh` (a migration 002 apaga a tabela `event` e o esforço
  no servidor: backup antes).
- Ícone do app ainda é o Rasko em pixel art (`scripts/icon`); trocar por um no
  visual novo pede imagem nova (skill `gerar-imagens`).
- Ritmo: com 4 hábitos diários a ~80% cada, o demo perde mais carta do que
  ganha (só ~40% dos dias completos). É o que ele pediu ("demorar"); confirmar
  depois de usar.
- Detalhes decididos por padrão (confirmar): perda sorteia entre cartas
  diferentes com a mesma chance; "3 repetidas" = 4 cópias, as 3 extras viram
  1 pacote; TCG Pocket fora do catálogo; marcar dia já virado não muda carta.

o no servidor: backup antes).

## Sobras antigas
- Formulário oferece 1–6x/semana e o servidor aceita 1–7: decidir se oferece 7x.
