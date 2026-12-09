# Missões de hoje

A tela inicial mostra a cena do esquadrão, o anel de missões feitas, o fôlego,
o poder e a lista dos hábitos de hoje. Marcar um hábito dá fôlego e o
esquadrão volta a explorar; desmarcar devolve.

## Sub-features

- `hoje-marcar` marca um hábito: botão vira `Desmarcar`, anel sobe, fôlego sobe.
- `hoje-desmarcar` desmarca: tudo volta e uma linha `done:false` entra no histórico.
- `hoje-cena` a cena passa de "descansa: sem fôlego" para "caminha pelo andar".
- `hoje-vazio` sem hábitos, a lista convida a criar um.

## How to get to it (user POV)

- Abrir o app (depois de coletar o Retorno, se ele aparecer).
- Aba `Hoje` na barra `Principal`.
- Botão `Coletar e ver missões` no Retorno.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`, `doctor` SAUDÁVEL. O seed tem 6 hábitos; hoje
  normalmente `Ler 20 páginas` já está marcado e `Meditar` não (o sorteio é
  fixo, mas confira no snapshot).

- **Abrir.** `sh $V ab open "$URL"`; cai no Retorno: `sh $V ab find role button click --name "Coletar e ver missões"` e `sh $V ab wait --text "Missões de hoje"`. A lista tem botões `Marcar <hábito>`.
- **Antes.** `sh $V snap hoje/01-antes`, `sh $V shot hoje/01-antes` e `sh $V ab get text ".big-num"` (fôlego, ex. `0h00`). A imagem do anel diz `1 de 5 missões feitas hoje`.
- **Marcar.** `sh $V ab find role button click --name "Marcar Meditar"` e `sh $V ab wait '[aria-label="Desmarcar Meditar"]'`. O anel passa a `2 de 5`, o fôlego sobe ~1h (`0h59`), a linha embaixo diz `explorando até HH:MM` e a cena vira `O esquadrão caminha pelo andar`.
- **Depois.** `sh $V snap hoje/02-depois` e `sh $V shot hoje/02-depois`.
- **Efeito gravado.** `sh $V api backup > "$EVIDENCE/hoje/03-backup.json"`: o último item de `checks` é o `habitId` de Meditar, `day` de hoje, `done: true` e `at` de agora. `sh $V api state` mostra `done` 2 e `folego.exploring` true.
- **Desmarcar.** `sh $V ab find role button click --name "Desmarcar Meditar"`, espere `[aria-label="Marcar Meditar"]`. Anel volta a `1 de 5`; `api backup` ganha outra linha `done: false` (a anterior fica).

## Gotchas

- `wait --text "2 de 5"` não funciona: esse texto é só `aria-label`; o visível é `2/5`.
- O fôlego cai em tempo real e a tela redesenha a cada 30 s: compare "subiu", não o valor exato, e re-snapshot antes de usar refs velhas.
- Dia é contado a partir da virada (06:00, America/Sao_Paulo): de madrugada "hoje" ainda é o dia anterior.
- Banco vazio não tem Hoje: sem herói escolhido, `#/` manda para `#/inicio`.
