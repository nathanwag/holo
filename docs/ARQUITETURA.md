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
- Ícone do app: `go run ./scripts/icon` desenha em Go (vetorial, 4×4 amostras
  por pixel) o contorno de carta com brilho e grava `web/assets/icons/*.png`.
- Cores e componentes da B · Vitrine (`DESIGN.md`) em `css/app.css`; Chakra
  Petch em `web/assets/fonts` (nada carregado de fora). Input com 16px para o
  Safari não dar zoom.
- App shell: `#app` é `position:fixed` na tela inteira e só a `.content` de
  cada tela rola; a barra de abas é o último filho, fora da rolagem. Não volte
  para `100dvh` com barra `sticky`: no iPhone em tela cheia a barra às vezes
  subia (altura errada no iOS e quique da rolagem).
  Barra de status `black`, não `black-translucent`: com a translúcida o iOS
  às vezes dá à página a altura da tela menos a barra de status (879 de 926)
  e não pinta os 47 pontos de baixo; nenhum CSS alcança essa faixa. A meta só
  vale ao pôr o app de novo na tela inicial.
- Os arquivos de `web/` saem com `Cache-Control: no-cache`: sem isso o app na
  tela inicial do iPhone continuava com o CSS/JS de antes do deploy.
