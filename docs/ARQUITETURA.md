# Telas (`web/`)

- Hash routing em `js/app.js`; cada tela é um módulo em `js/views/` com
  `view(ctx)` que devolve `{ html, actions, mount }`.
- `html` (`js/ui.js`) escapa os valores; template aninhado entra cru.
  Eventos: `data-click`, `data-change` e `data-submit` com o nome da ação; o
  `#view` tem um handler só por tipo, porque os filhos são recriados.
- Número de regra não se copia no JS: o servidor manda pronto o que a tela
  mostra (`dexTotal`, faixa da carta). Precisa de outro? Exponha na API.
- Ao abrir o app (ou voltar a ele), `app.js` vai para a Virada (`#/virada`)
  se o `/api/state` tem `unseen`: as cartas ganhas e perdidas que o jogador
  ainda não viu. "Guardar no álbum" faz `PUT /api/seen`.
- Cartas: `js/cards.js` (`cardImg`) aponta para `api/cards/{id}/{low|high}`;
  o servidor baixa do TCGdex na primeira vez. Telas da coleção: Hoje (vitrine
  da Pokédex com o leque das 3 últimas cartas, hábitos do dia em blocos que se
  marcam no toque, semanais com anel), Virada (cartas viradas que abrem no
  toque, perdas embaixo) e Coleção (`#/album`; `#/album?set=<id>` mostra o set
  inteiro em 3 colunas, bolso vazio com o número da carta).
- Ícone do app: `go run ./scripts/icon` gera `web/assets/icons/*.png` a partir
  de `web/assets/sprites/rasko.png` (pixel art da época da torre; ainda não
  trocado para o visual novo).
- Cores e componentes da B · Vitrine (`DESIGN.md`) em `css/app.css`; Chakra
  Petch em `web/assets/fonts` (nada carregado de fora). Input com 16px para o
  Safari não dar zoom.
