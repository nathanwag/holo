# Recomeçar a torre

Em Ajustes, `Recomeçar a torre do zero` apaga heróis, moedas e itens depois de
confirmar, e leva à escolha de herói. Hábitos e histórico ficam.

## Sub-features

- `recomecar-cancelar` dispensar o confirm não muda nada.
- `recomecar-confirmar` aceitar zera o jogo e abre `#/inicio`.
- `recomecar-mantem-habitos` hábitos e checks continuam lá.

## How to get to it (user POV)

- Aba `Ajustes`, seção DADOS, linha `Recomeçar a torre do zero`.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`, `doctor` SAUDÁVEL, Retorno já coletado (ver `retorno.md`).

- **Antes.** `sh $V api backup > "$EVIDENCE/recomecar/00-backup.json"` (conte `habits`, `checks`, `events`).
- **Abrir Ajustes.** `sh $V ab find role link click --name "Ajustes"` e `sh $V ab wait --text "Recomeçar a torre"`.
- **Cancelar.** `sh $V ab find role button click --name "Recomeçar a torre do zero"` e `sh $V ab dialog dismiss`. A tela continua em Ajustes; `api state` ainda tem `game.started` true.
- **Confirmar.** Clique de novo e `sh $V ab dialog accept`; `sh $V ab wait --text "Escolha seu herói"`; `get url` termina em `#/inicio`. `sh $V snap recomecar/01-inicio` e `sh $V shot recomecar/01-inicio`.
- **Efeito gravado.** `sh $V api backup > "$EVIDENCE/recomecar/02-backup.json"`: mesmos `habits` e `checks` de antes (no demo: 6 e 68), `events` vazio (`[]` ou `null`); `api state` com `game.started` false.

## Gotchas

- O texto da linha é `Recomeçar a torre do zero`; o confirm diz "Recomeçar a torre? Heróis, moedas e itens somem; hábitos e histórico ficam."
- Com o confirm aberto, `wait`, `snapshot` e `find` falham até `dialog accept`/`dismiss`.
