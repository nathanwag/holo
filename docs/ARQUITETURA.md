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
  o servidor baixa do TCGdex na primeira vez. Telas da coleção: Hoje (bloco da
  Pokédex), Virada e Álbum (`#/album`, `#/album?set=<id>`).
- Ícone do app: `go run ./scripts/icon` gera `web/assets/icons/*.png` (o
  Rasko na porta da torre, pixel art 36×36 ampliado).
- Sprites 0x72 em `web/assets/sprites`: sobra do jogo de torre, sem uso nas
  telas atuais. Ficam até o usuário decidir o visual novo.
- Cores e componentes do Apollo em `css/app.css`; fontes em `web/assets/fonts`
  (nada carregado de fora). Input com 16px para o Safari não dar zoom.
