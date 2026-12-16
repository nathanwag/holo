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
  ainda não viu. "Guardar na coleção" faz `PUT /api/seen`.
- Cartas: `js/cards.js` (`cardImg`) aponta para `api/cards/{id}/{low|high}`;
  o servidor baixa do TCGdex na primeira vez. A `high` (600px, a maior do
  TCGdex) vale até na grade: a `low` (245px) fica borrada no iPhone.
- Telas: Hoje (faixa com a carta do dia e listas de diários e semanais),
  Virada (uma carta por vez, da mais comum para a mais rara, na ordem em que o `unseen` já vem; abre no toque, "Próxima" passa, e no fim aparecem todas, as perdas e o "Guardar na coleção"; rara treme antes, ultra rara e especial
  abrem num `<dialog>` no centro, `spotlight`), Coleção (`#/album`;
  `?set=<id>` mostra o set em 3 colunas), Hábitos (`#/habitos`; "Todo dia" e "Na semana" como na Hoje; `?ordem=1` é o modo Ordenar: arrastar pela alça ou setas no teclado grava `PUT /api/habits/order` a cada troca), Pokédex (`#/pokedex`, arte de
  `api/pokemon/{n}`, silhueta por CSS em quem não foi liberado) e Hábito (a
  grade de 12 semanas corrige dias passados sem mudar carta).
- Carta cheia: `js/viewer.js` (`showCard`) abre um `<dialog>`; ultra rara e
  especial inclinam com o ponteiro.
- Ícone do app: `go run ./scripts/icon` desenha em Go (vetorial, 4×4 amostras
  por pixel) o contorno de carta com brilho e grava `web/assets/icons/*.png`.
- Cores (preto e branco do ícone) e componentes do `DESIGN.md` em `css/app.css`; Chakra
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
- Lembrete (Web Push): `web/sw.js` só recebe o push e abre o app no toque
  (nada de cache). Ajustes inscreve o aparelho (`POST /api/push`); só existe
  em HTTPS, então no iPhone o app precisa estar na tela de início pelo
  endereço do Tailscale (porta 10000), não pelo `http://habit-idle.local`. O
  `main` chama `Server.Remind` a cada 30 s: manda uma vez por dia no
  `remindAt`, só até 1 h depois dele (servidor fora do ar ou horário trocado
  não dão lembrete atrasado), e tira a inscrição que o serviço de push diz que
  acabou (404/410). Chaves VAPID e inscrições (tabelas `push` e `push_sub`)
  ficam fora do backup: valem só neste servidor.
- Os arquivos de `web/` saem com `Cache-Control: no-cache`: sem isso o app na
  tela inicial do iPhone continuava com o CSS/JS de antes do deploy.
