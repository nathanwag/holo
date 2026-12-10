# Estado

Atualizado: 2026-12-10 por Claude Code

## Em andamento
Rasko virou coleção de cartas de Pokémon (regras fechadas com o usuário em
10/12/2026, agora em `docs/regras.md` e `AGENTS.md`). Tudo no branch `cartas`,
sem push e sem deploy: backend, testes, catálogo do TCGdex e telas funcionais
no estilo antigo (Apollo escuro), só para funcionar.

## Esperando o usuário
- **Escolher a cara nova** entre os 3 protótipos (artifact privado):
  https://claude.ai/artifact/XL6jGu9pjXr27u12XfRXjM
  A · Fichário (branco, um vermelho, lista limpa; recomendada),
  B · Vitrine (escuro sem pixel art, cartas em leque, holográfico),
  C · Placar (claro, estilo Duolingo, chama da sequência).
  HTML local no scratchpad da sessão (pode ter sumido; o artifact fica).
- Sprites 0x72 / pixel art: ficam ou saem? (o usuário pediu "calma").
- Ritmo: com 4 hábitos diários a ~80% cada, o demo perde mais carta do que
  ganha (só ~40% dos dias completos). É o que ele pediu ("demorar"); confirmar
  depois de usar.
- Detalhes decididos por padrão (confirmar): perda sorteia entre cartas
  diferentes com a mesma chance; "3 repetidas" = 4 cópias, as 3 extras viram
  1 pacote; TCG Pocket fora do catálogo; marcar dia já virado não muda carta.

## Próximo passo
Depois da escolha: registrar no `DESIGN.md` (Decisões, com data, e trocar a
direção Apollo), refazer `web/css/app.css` e as telas (`today`, `virada`,
`album`, hábitos, ajustes) na direção escolhida, tirar CSS/sprites da torre
que sobrarem, novo ícone se mudar a marca, verificar com
`.claude/skills/verify-habit-idle`. Aí merge no `main` e `sh scripts/deploy.sh`
(a migration 002 apaga a tabela `event` e o esforço no servidor: backup antes).

## Sobras antigas
- Formulário oferece 1–6x/semana e o servidor aceita 1–7: decidir se oferece 7x.
