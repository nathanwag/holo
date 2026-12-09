# Hábitos

A aba Hábitos lista os ativos (com sequência) e os arquivados. Dali se cria um
hábito (nome, frequência, esforço), se abre o detalhe com 12 semanas e se
edita, arquiva ou apaga.

## Sub-features

- `habitos-criar` formulário `Novo hábito` cria e volta à lista.
- `habitos-validar` nome vazio mostra erro no alerta do formulário.
- `habitos-detalhe` o detalhe mostra o calendário de 12 semanas.
- `habitos-editar` `Salvar` muda nome/frequência a partir de hoje.
- `habitos-arquivar` `Arquivar` move para ARQUIVADOS; `Reativar` volta.
- `habitos-apagar` `Apagar` (com confirmação) remove hábito e histórico.

## How to get to it (user POV)

- Aba `Hábitos` na barra `Principal`, botão `Novo`.
- Link `Gerenciar` em Missões de hoje.
- Link `Crie um` em Hoje quando não há hábito.
- Tocar no nome de um hábito em Hoje abre o detalhe.

## Driving it with agent-browser

Preconditions:

- `sh $V launch` + escolher herói (ver `inicio.md`), ou `sh $V launch --demo` para editar hábitos com histórico.

- **Abrir o formulário.** `sh $V ab find role link click --name "Hábitos"`, depois `sh $V ab find role link click --name "Novo"` e `sh $V ab wait --text "Novo hábito"`. Há `textbox "NOME"`, `Todo dia`, `Dias fixos`, `X por semana`, `leve, 1h de fôlego`, `médio, 2h de fôlego`, `pesado, 3h de fôlego` e `Criar hábito`.
- **Preencher.** `sh $V ab find label "NOME" fill "Ler 10 páginas"`, `sh $V ab find role button click --name "X por semana"`, `sh $V ab find role button click --name "2x"`, `sh $V ab find role button click --name "pesado, 3h de fôlego"`. `sh $V snap habitos/01-form`.
- **Criar.** `sh $V ab find role button click --name "Criar hábito"` e `sh $V ab wait --text "1 ATIVOS"` (no banco vazio). A lista tem o link `Ler 10 páginas 2x por semana · +3h 0 sem`. `sh $V shot habitos/02-lista`.
- **Efeito gravado.** `sh $V api habits > "$EVIDENCE/habitos/03-habits.json"`: `effort` 180 e `current.schedule` `{"kind":"weekly","times":2}`.
- **Editar.** Toque no hábito (`find role link click --name "Ler 10 páginas"`), depois `Editar`, troque o nome e `Salvar`. O detalhe mostra o nome novo; `api habits/<id>` também.
- **Arquivar.** No formulário de edição, `find role button click --name "Arquivar"`. A lista mostra a seção `ARQUIVADOS`; `current.archived` vira true.
- **Apagar.** No formulário, `find role button click --name "Apagar"` e `sh $V ab dialog accept`. O hábito some da lista e de `api habits`.

## Gotchas

- `Apagar` abre `confirm()`: sem `dialog accept` todo comando seguinte falha.
- O snapshot não mostra `aria-pressed` das escolhas: confira com `get attr` ou pelo resultado gravado.
- O formulário guarda rascunho entre re-renders; sair sem salvar pelo `Voltar` descarta.
- Hábito semanal mostra a sequência em semanas (`0 sem`); diário em dias (`0d`).
