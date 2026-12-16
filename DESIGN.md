---
name: Holo
description: Tracker de hábitos que vira coleção de cartas de Pokémon, em preto e branco como o ícone.
colors:
  preto: "#111111"
  superficie: "#1a1a1a"
  superficie-alta: "#222222"
  superficie-baixa: "#161616"
  linha: "#333333"
  linha-suave: "#232323"
  linha-forte: "#3a3a3a"
  barra: "#111111"
  branco: "#f5f5f5"
  cinza: "#a3a3a3"
  cinza-fraco: "#8c8c8c"
  tinta-sobre-branco: "#555555"
  perda: "#ff8fa8"
  perda-borda: "#5a2440"
  perda-fundo: "#241327"
  holo-rosa: "#ff7ad9"
  holo-ciano: "#7af0ff"
  holo-limao: "#c6f432"
  holo-ouro: "#ffd36e"
typography:
  display:
    fontFamily: "Chakra Petch, system-ui, sans-serif"
    fontSize: "28px"
    fontWeight: 700
  numero:
    fontFamily: "Chakra Petch, system-ui, sans-serif"
    fontSize: "44px"
    fontWeight: 700
  body:
    fontFamily: "Chakra Petch, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.4
  titulo-interno:
    fontFamily: "Chakra Petch, system-ui, sans-serif"
    fontSize: "19px"
    fontWeight: 700
  botao:
    fontFamily: "Chakra Petch, system-ui, sans-serif"
    fontSize: "17px"
    fontWeight: 700
  label:
    fontFamily: "Chakra Petch, system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 400
  mini:
    fontFamily: "Chakra Petch, system-ui, sans-serif"
    fontSize: "12px"
    fontWeight: 400
rounded:
  leque: "5px"
  carta: "7px"
  holo: "9px"
  controle: "10px"
  pequeno: "12px"
  bloco: "14px"
  vitrine: "18px"
  pilula: "999px"
spacing:
  tela: "20px"
  grade: "10px"
components:
  botao-primario:
    backgroundColor: "{colors.branco}"
    textColor: "{colors.preto}"
    rounded: "{rounded.bloco}"
    height: "52px"
  bloco-habito:
    backgroundColor: "{colors.superficie}"
    textColor: "{colors.branco}"
    rounded: "{rounded.bloco}"
  bloco-habito-feito:
    backgroundColor: "{colors.branco}"
    textColor: "{colors.preto}"
    rounded: "{rounded.bloco}"
  vitrine:
    backgroundColor: "{colors.superficie-alta}"
    textColor: "{colors.branco}"
    rounded: "{rounded.vitrine}"
  campo:
    backgroundColor: "{colors.superficie}"
    textColor: "{colors.branco}"
    rounded: "{rounded.bloco}"
    height: "48px"
---

# Design System: Holo

## Overview

**Creative North Star: "A carta em contorno"**

Preto, branco e cinzas, como o ícone (contorno branco de carta sobre `#111111` com um brilho de quatro pontas). As cartas são a única coisa colorida de verdade; o branco cheio marca o que está feito e a ação. Parece um app de lista direto, não um jogo: nada de pixel art. Estrutura da B · Vitrine (10/12/2026) nas outras telas, com a paleta trocada em 11/12/2026; a Hoje é a opção F da rodada 2. App de celular, uma coluna de até 480px.

**Key Characteristics:**
- Tema escuro único, preto `#111111`.
- Branco cheio só para feito, ação, aba ativa e progresso.
- Brilho de quatro pontas só quando o dia fecha (carta do dia na Hoje).
- Chakra Petch em tudo (400 e 700), servida de `web/assets/fonts`.
- As cartas aparecem inteiras (proporção 245×342) e nunca são recortadas.

## Colors

Preto em camadas (preto, superfície, superfície-alta) com linhas cinza; o branco é a cor de ação. Os valores vivem em `web/css/app.css` (`--accent` é o branco).

### Primary
- **Branco** (branco): texto, hábito feito (círculo cheio), botão principal, aba ativa, barras de progresso. Texto sobre branco é preto; o secundário sobre branco é `tinta-sobre-branco`.

### Neutral
- **Preto** (preto, barra): fundo e barra de abas.
- **Superfície** (superficie, superficie-alta, superficie-baixa): blocos, campos, linhas em hover.
- **Linhas** (linha, linha-suave, linha-forte): divisórias e bordas.
- **Cinza** (cinza, cinza-fraco): texto secundário e rótulos (contraste ≥ 4,5 sobre a superfície).

### Accent
- **Holo** (holo-rosa, holo-ciano, holo-limao, holo-ouro): só o reflexo que passa na carta rara e o brilho ao inclinar a ultra rara ou especial. Nunca como borda em volta da carta (rejeitada em 11/12/2026).
- **Perda** (perda, perda-borda, perda-fundo): só carta perdida, dia falhado e erro.

### Named Rules
**A Regra da Carta.** A carta é a imagem mais forte da tela: nada de sombra colorida, filtro ou moldura sobre ela; nas raras, só o reflexo holo passando. Carta perdida aparece em cinza.

## Typography

**Fonte única:** Chakra Petch (400 e 700), com system-ui.

**Character:** angulosa e técnica sem ser pixel; os números grandes (Pokédex) carregam a tela.

### Hierarchy
- **Display** (700, 28px): título das telas.
- **Número** (700, 40–44px): Pokédex na Coleção.
- **Body** (400, 15px/1.4; 16px em campos): nomes de hábito e texto.
- **Label** (400, 13px, lavanda): rótulos de seção e legendas.

## Layout

Coluna única de até 480px com 20px de margem lateral. Hoje em listas de linhas de 48px; coleção em grade de **3 colunas** com 8px de espaço (tamanho da opção A). Barra de 4 abas fixa embaixo (Hoje, Coleção, Hábitos, Ajustes). Alvos de toque de 44px no mínimo.

## Elevation & Depth

Profundidade por tom (preto → superfície → superfície-alta) e borda de 1,5px. Sem sombras. Campo de texto tem borda cinza-fraco (a linha some sobre a superfície).

## Shapes

Blocos com 14px, vitrine com 18px, cartas com 7px, círculo de marcar de 24px. Barra segmentada para metas semanais; anéis (conic-gradient) para progresso de set.

## Components

### Buttons
- **Primary:** branco com texto preto, 52px, 700 17px, cantos de 14px.
- **Ghost:** transparente com borda de 1,5px em linha, 48px.

### Tela Hoje (opção F)
- **Faixa do topo:** miniatura da carta do dia (54px, `feitos/diários`), tracejada enquanto falta e com contorno branco e brilho quando o dia fecha; título "Hoje" com a frase do que falta; Pokédex e sequência à direita (vão para a Coleção).
- **Todo dia:** linhas de 48px, nome à esquerda e círculo de 24px à direita (cheio de branco com check quando feito; o nome fica cinza).
- **Na semana:** a mesma linha, com a barra segmentada (um traço por vez da meta) e o `x/y` à direita; "· hoje ✓" quando marcado hoje.

### Cartas
- **Abertura:** cada carta nova começa virada (verso listrado com DIA, SEMANA ou REPETIDAS) e vira no toque, sem entregar a raridade. Rara e pacote da semana: o verso treme e acende 0,7 s e a carta vira com um pulo e um reflexo. Ultra rara e especial: vai para o centro (fundo escuro), vira grande e balança com o reflexo; toque para guardar. Movimento reduzido: só vira.
- **Coleção:** grade de 3 colunas; bolso vazio é um retângulo vitrine com o número da carta.

### Pokédex
- Tela própria (`#/pokedex`), aberta pelo bloco da Pokédex na Coleção. Os 1025 Pokémon por geração (Kanto a Paldea, em seções que abrem e fecham; abre a primeira com algum liberado), grade de 4 colunas com a arte oficial. Quem não foi liberado aparece em silhueta preta, só com o número; liberado mostra a arte e o nome. Pedido em 11/12/2026.

### Carta cheia
- Toque numa carta da Coleção (últimas cartas e sets) abre a carta grande num `<dialog>` escuro, com nome e raridade embaixo e ✕ no canto. Ultra rara e especial inclinam com o dedo, com o brilho holo acompanhando (sem inclinar com movimento reduzido). Pedido em 11/12/2026.

### Navigation
- Barra de 4 abas em Chakra Petch 13px; a ativa fica branca e em negrito.

### Grade de 12 semanas
- Cada dia que valia para o hábito é um botão: o toque seleciona (contorno branco) e embaixo aparece o dia com "Marcar feito" ou "Desmarcar". Corrige o histórico; a coleção não muda (decidido em 11/12/2026).
- Feito: quadrado branco. Falhou: fundo de perda com um risco diagonal rosa (a forma diz "falhou", não só a cor). Hoje: contorno branco.

### Avisos e toque
- Toast no rodapé, acima da barra; erro tem borda rosa e fica até o toque.
- Hover só com mouse (`@media (hover:hover)`); sem o cinza de toque do iOS nos blocos.

## Do's and Don'ts

### Do:
- **Do** mostrar a carta inteira, na proporção dela.
- **Do** usar o branco cheio só para feito, ação e progresso.

### Don't:
- **Don't** voltar para pixel art, Pixelify ou o dourado da torre.
- **Don't** voltar para o roxo-noite com verde-limão (trocado em 11/12/2026).
- **Don't** pôr borda colorida (holo) em volta da carta; o holo é só reflexo, nas raras.
- **Don't** usar marca ou logo Pokémon; só as imagens das cartas.

## Decisões

O que o usuário aprovou e rejeitou, com a data. Siga sem perguntar de novo; decisão nova entra aqui na hora.

### Nome e ícone (10/12/2026)

- **Nome: Holo** (o app e o repo). Sugeridos também "Virada" e "Pacotinho"; o usuário escolheu Holo. Nada com "poké"/"dex" no nome: o repo é público.
- **Ícone (11/12/2026): o das duas cartas em leque foi rejeitado** depois de visto no app; novas opções geradas pelo Codex para escolher.
- **Ícone, 1ª rodada do Codex (11/12/2026): rejeitadas todas as 6** (carta holo com check, pacote rasgado, estrela holo, carta flat limão, letra H holo, pilha de cartas). Motivo: quer algo **mais minimalista** e **não gostou das cores** (roxo-noite com holo arco-íris e limão). Evitar render 3D, brilho e foil no ícone.
- **Ícone aprovado (11/12/2026): contorno branco de carta sobre preto `#111111`, com um brilho de quatro pontas no canto superior direito** (a opção 4 da 2ª rodada, minimalista em duas cores; redesenhado em `go run ./scripts/icon`). Recusadas na mesma rodada: carta com check em off-white, carta branca inclinada no vermelho, duas cartas no azul, carta marinho com furo no creme, carta com check vazado no verde.
- ~~Ícone: duas cartas em leque~~ sobre o roxo-noite, a de trás com o verso listrado e a da frente com borda holo e um check limão (`go run ./scripts/icon`). Recusadas: verso com borda holo sozinho e um "V" em forma de carta.

### Direção atual (10/12/2026)

- **Aprovada a B · Vitrine** entre as três opções do protótipo (https://claude.ai/artifact/XL6jGu9pjXr27u12XfRXjM): escuro sem pixel art, hábitos em blocos que ficam limão, cartas em leque, pacote da semana holográfico, sets com anel.
- **Coleção no tamanho da A:** na B as cartas da coleção ficaram pequenas demais (4 colunas); usar a grade de 3 colunas da A · Fichário.
- Rejeitadas: A · Fichário (branca, lista estilo Things) e C · Placar (estilo Duolingo). Motivo: o usuário gostou mais da B; da A só a grade.
- O usuário enjoou do pixel art escuro com dourado (Apollo) e quis algo mais prático e direto, ainda com cara de jogo.

### Tela Hoje, nova rodada (11/12/2026)

- O usuário não estava gostando da Hoje (cores e estrutura) e pediu opções seguindo o ícone (preto `#111111`, branco, brilho de 4 pontas). Protótipo: `docs/prototipos/2026-12-11-hoje.html` (A Contorno, B Lista direta, C Carta do dia, D Semana em cartas).
- **Escolhida: mistura.** Topo da **C** (carta em contorno no centro com o progresso dos diários e o brilho quando o dia fecha); **Todo dia** como a lista da **B** (linhas com círculo de marcar, não blocos); **Na semana** como a **D** (blocos com barra segmentada `x/y`), com os rótulos de seção da D ("Todo dia 1/1", "Na semana").
- Rejeitado: hábitos diários como blocos/cards (A, D); a lista da B para os semanais; a faixa de 7 dias da D (não pedida).
- **Rodada 2** (`docs/prototipos/2026-12-11-hoje-2.html`), pedida porque o topo da C ocupava muito e a lista ia crescer: **escolhida a F**. Topo em faixa (miniatura da carta do dia com `feitos/diários` ao lado do título, brilho quando fecha; Pokédex à direita), **Todo dia** e **Na semana** como linhas de 48 pontos; o semanal tem a barra segmentada e o `x/y` à direita. Recusadas: E (semanais em blocos) e G (feitos recolhidos, carta no centro).
- **Paleta do ícone no app inteiro** (escolhido 11/12/2026): preto, branco e cinzas em todas as telas; as outras telas só trocam de cor, sem mudar de estrutura. Sai o roxo-noite com verde-limão.

### Abrir carta rara (11/12/2026)

- Protótipo: `docs/prototipos/2026-12-11-carta-rara.html` (A Brilho, B Suspense, C Destaque, e a carta cheia na coleção).
- **Escolhida: B + C por raridade.** Rara e pacote da semana: o verso treme e acende, depois a carta vira com um pulo e um reflexo passa (B). Ultra rara e especial: a carta vai para o centro com o fundo escuro, vira grande e fica balançando com o reflexo (C). Comum e incomum abrem como antes. O verso não entrega a raridade.
- **Rejeitada a borda colorida (holo arco-íris) em volta da carta**: "fica muito estranha". Sai da virada, da coleção e da carta cheia; a raridade aparece na animação, no reflexo e no brilho ao inclinar.
- Carta cheia na coleção aprovada ("bem top").
- Qualidade: o TCGdex vai até 600×825; a grade passa a usar essa imagem (a de 245 ficava borrada no iPhone).

### Aba Hábitos (16/12/2026)

- Pedido do usuário: a aba Hábitos separa **Todo dia** e **Na semana**, como a Hoje, e dá para **reordenar**; a Hoje segue essa ordem. Reordenar é um modo à parte (botão "Ordenar"/"Concluir" ao lado do "Novo"), arrastando pela alça de três traços à direita.

### Virada uma carta por vez (16/12/2026)

- Pedido do usuário: as cartas da virada aparecem **uma de cada vez, da mais comum para a mais rara** (a rara fica para o fim). Carta grande no centro com "1 de N"; toque abre, "Próxima" passa; depois da última, todas em grade com as perdas e o "Guardar na coleção". Substitui a grade de versos de 2 colunas.

### iPhone na tela inicial (11/12/2026)

- **Barra de status preta sólida (`black`), aprovada depois de testada no iPhone.** Com a translúcida a barra de abas ficava fora do lugar (subia ou era cortada embaixo). Não voltar para `black-translucent`; detalhe em `docs/ARQUITETURA.md`.

### Direção anterior (até 10/12/2026, substituída)

O visual é o "L1 Apollo" do canvas de design (telas `M-*`): https://claude.ai/artifact/EMqnb19jYs5aef2X51kq2f

Pixel art com os sprites do 0x72 DungeonTileset II (CC0); cores e componentes do Apollo em `web/css/app.css`; fontes locais em `web/assets/fonts`. Os detalhes de implementação (fitas de sprite, cena de batalha, animações) estão em `docs/ARQUITETURA.md`.
