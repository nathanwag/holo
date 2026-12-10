# Recomeçar a coleção

Em Ajustes, `Recomeçar a coleção do zero` apaga todas as cartas depois de
confirmar e volta a Hoje. Hábitos e histórico ficam; a coleção recomeça no dia.

## Sub-features

- `recomecar-cancelar` dispensar o confirm não muda nada.
- `recomecar-confirmar` aceitar zera a coleção e abre `#/`.
- `recomecar-mantem-habitos` hábitos e checks continuam lá.

## How to get to it (user POV)

- Aba `Ajustes`, seção DADOS, linha `Recomeçar a coleção do zero`.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`, `doctor` SAUDÁVEL, Virada guardada (ver `virada.md`).

- **Antes.** `sh $V api backup > "$EVIDENCE/recomecar/00-backup.json"` (conte `habits`, `checks`, `pulls`).
- **Abrir Ajustes.** `sh $V ab find role link click --name "Ajustes"`.
- **Cancelar.** `sh $V ab find role button click --name "Recomeçar a coleção do zero"` e `sh $V ab dialog dismiss`: `api state` ainda tem `owned` > 0.
- **Confirmar.** Clique de novo e `sh $V ab dialog accept`; volta a `#/` com a vitrine `Coleção: 0 de 1025 na Pokédex, 0 cartas`.
- **Efeito gravado.** `sh $V api backup > "$EVIDENCE/recomecar/01-backup.json"`: mesmos `habits` e `checks`, `pulls` vazio.

## Gotchas

- Com o confirm aberto, `wait`, `snapshot` e `find` falham até `dialog accept`/`dismiss`.
