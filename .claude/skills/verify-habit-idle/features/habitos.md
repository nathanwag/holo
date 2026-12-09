# Hábitos

A aba Hábitos lista os ativos (com sequência) e os arquivados. Dali se cria um
hábito (nome, frequência, esforço), se abre o detalhe com 12 semanas e se
edita, arquiva ou apaga.

## Sub-features

- `habitos-criar` formulário `Novo hábito` cria e volta à lista.
- `habitos-validar` nome vazio mostra `nome vazio` no alerta e não sai do formulário.
- `habitos-detalhe` o detalhe mostra o calendário de 12 semanas.
- `habitos-editar` `Salvar` muda nome/frequência a partir de hoje e volta ao detalhe.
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

- **Abrir o formulário.** `sh $V ab find role link click --name "Hábitos"`, depois `sh $V ab find role link click --name "Novo"` e `sh $V ab wait --text "Novo hábito"`. Há `textbox "NOME"`, `Todo dia`, `Dias fixos`, `X por semana`, `leve, 1h de fôlego`, `médio, 2h de fôlego`, `pesado, 3h de fôlego` e `Criar hábito`. Pelo Hoje vazio, `sh $V ab find role link click --name "Crie um"` leva ao mesmo `#/habito/novo`; `Gerenciar` em Hoje abre `#/habitos`.
- **Validar.** No formulário vazio, `sh $V ab find role button click --name "Criar hábito"`. `sh $V ab get text "#err"` dá `nome vazio` e a URL continua `#/habito/novo`. `sh $V snap habitos/00-validacao`.
- **Preencher.** `sh $V ab find label "NOME" fill "Ler 10 páginas"`, `sh $V ab find role button click --name "X por semana"`, `sh $V ab find role button click --name "2x"`, `sh $V ab find role button click --name "pesado, 3h de fôlego"`. `sh $V snap habitos/01-form`.
- **Criar.** `sh $V ab find role button click --name "Criar hábito"` e `sh $V ab wait --text "1 ATIVOS"` (no banco vazio). A lista tem o link `Ler 10 páginas 2x por semana · +3h 0 sem`. `sh $V shot habitos/02-lista`.
- **Efeito gravado.** `sh $V api habits > "$EVIDENCE/habitos/03-habits.json"`: `effort` 180 e `current.schedule` `{"kind":"weekly","times":2}`.
- **Detalhe pelo Hoje.** `sh $V ab find role link click --name "Hoje"`, depois `sh $V ab find role link click --name "Ler 10 páginas semanal"` (em Hoje o link junta nome e frequência: `semanal · 0/2` ou `missão do dia`). URL `#/habito?id=1`, título `Ler 10 páginas`, link `Editar` e a imagem `Calendário das últimas 12 semanas`. `sh $V snap habitos/04-detalhe`.
- **Editar.** `sh $V ab find role link click --name "Editar"` e `sh $V ab wait --text "Editar hábito"` (botões `Salvar`, `Arquivar`, `Apagar`). `sh $V ab find label "NOME" fill "Ler 15 páginas"`, `sh $V ab find role button click --name "Todo dia"`, `sh $V ab find role button click --name "Salvar"`. Volta ao detalhe com o título `Ler 15 páginas`; `sh $V api habits/1` tem `current.schedule` `{"kind":"daily"}`.
- **Arquivar.** `Editar` de novo e `sh $V ab find role button click --name "Arquivar"`: volta ao detalhe. `sh $V ab find role link click --name "Voltar"` e `sh $V ab wait --text "ARQUIVADOS"`; `api habits` tem `current.archived` true. `Reativar` (mesmo lugar) desfaz.
- **Apagar.** Em `Editar`, `sh $V ab find role button click --name "Apagar"` e `sh $V ab dialog dismiss`: nada muda. Repita com `sh $V ab dialog accept`: cai em `#/habitos` com `Crie o primeiro hábito` e `sh $V api habits` devolve `[]`.

## Gotchas

- `Apagar` abre `confirm()`: sem `dialog accept` todo comando seguinte falha.
- O snapshot não mostra `aria-pressed` das escolhas: confira com `get attr` ou pelo resultado gravado.
- O formulário guarda rascunho entre re-renders; sair sem salvar pelo `Voltar` descarta.
- Hábito semanal mostra a sequência em semanas (`0 sem`); diário em dias (`0d`).
- Editar no mesmo dia em que o hábito foi criado substitui a versão do dia em vez de criar outra: `versions` continua com um item.
- Sem hábitos, `api habits` dá `[]` mas `api backup` dá `"habits": null`; trate `null` como lista vazia ao contar.
