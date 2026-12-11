---
name: Holo
description: Tracker de hábitos que vira coleção de cartas de Pokémon, em vitrine escura com verde-limão.
colors:
  noite: "#15101f"
  vitrine: "#211936"
  vitrine-alta: "#2a1f45"
  linha: "#33284f"
  linha-suave: "#2a2140"
  linha-forte: "#3a2e58"
  vitrine-baixa: "#1c1530"
  barra: "#100c18"
  texto: "#f2edfb"
  lavanda: "#a99cc6"
  lavanda-fraca: "#8a7fa8"
  limao: "#c6f432"
  limao-escuro: "#3b4a0c"
  perda: "#ff8fa8"
  perda-borda: "#5a2440"
  perda-fundo: "#241327"
  holo-rosa: "#ff7ad9"
  holo-ciano: "#7af0ff"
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
    backgroundColor: "{colors.limao}"
    textColor: "{colors.noite}"
    rounded: "{rounded.bloco}"
    height: "52px"
  bloco-habito:
    backgroundColor: "{colors.vitrine}"
    textColor: "{colors.texto}"
    rounded: "{rounded.bloco}"
  bloco-habito-feito:
    backgroundColor: "{colors.limao}"
    textColor: "{colors.noite}"
    rounded: "{rounded.bloco}"
  vitrine:
    backgroundColor: "{colors.vitrine-alta}"
    textColor: "{colors.texto}"
    rounded: "{rounded.vitrine}"
  campo:
    backgroundColor: "{colors.vitrine}"
    textColor: "{colors.texto}"
    rounded: "{rounded.bloco}"
    height: "48px"
---

# Design System: Holo

## Overview

**Creative North Star: "A vitrine do colecionador"**

Fundo roxo quase preto, as cartas são a única coisa colorida de verdade e o verde-limão marca o que já está feito e a ação. Parece uma carteira de cartões ou um app de abrir pacote, não um jogo: nada de pixel art. É a opção **B · Vitrine** do protótipo (https://claude.ai/artifact/XL6jGu9pjXr27u12XfRXjM), com a grade da coleção no tamanho da opção A (3 colunas). App de celular, uma coluna de até 480px.

**Key Characteristics:**
- Tema escuro único, roxo-noite.
- Verde-limão só para feito, ação e progresso.
- Chakra Petch em tudo (400 e 700), servida de `web/assets/fonts`.
- Cantos generosos: 14px nos blocos, 18px na vitrine, 7px nas cartas.
- As cartas aparecem inteiras (proporção 245×342) e nunca são recortadas.

## Colors

Roxo-noite em camadas (noite, vitrine, vitrine-alta) com linhas lavanda; o limão é a única cor de ação. Os valores vivem em `web/css/app.css`.

### Primary
- **Limão** (limao): hábito feito (o bloco inteiro fica limão), botão principal, aba ativa, sequência e o anel da meta semanal.

### Neutral
- **Noite** (noite): fundo e texto sobre o limão. **Barra** (barra): barra de abas.
- **Vitrine** (vitrine, vitrine-alta): blocos de hábito, campos, o bloco da Pokédex.
- **Linhas** (linha, linha-suave): bordas de 1,5px e divisórias.
- **Texto** (texto) e **lavanda** (lavanda, lavanda-fraca): principal e secundário.

### Accent
- **Holo** (holo-rosa, holo-ciano, limao, holo-ouro): só a borda holográfica do pacote da semana e de carta ultra rara ou especial, e a barra da Pokédex (ciano → limão).
- **Perda** (perda, perda-borda, perda-fundo): só o aviso de carta perdida.

### Named Rules
**A Regra da Carta.** A carta é a imagem mais forte da tela: nada de sombra colorida, filtro ou moldura sobre ela além do holo das raras. Carta perdida aparece em cinza.

## Typography

**Fonte única:** Chakra Petch (400 e 700), com system-ui.

**Character:** angulosa e técnica sem ser pixel; os números grandes (Pokédex) carregam a tela.

### Hierarchy
- **Display** (700, 28px): título das telas.
- **Número** (700, 40–44px): Pokédex.
- **Body** (400, 15px/1.4; 16px em campos): nomes de hábito e texto.
- **Label** (400, 13px, lavanda): rótulos de seção e legendas.

## Layout

Coluna única de até 480px com 20px de margem lateral. Hábitos do dia em grade de 2 colunas; coleção em grade de **3 colunas** com 8px de espaço (tamanho da opção A). Barra de 4 abas fixa embaixo (Hoje, Coleção, Hábitos, Ajustes). Alvos de toque de 44px no mínimo.

## Elevation & Depth

Profundidade por tom (noite → vitrine → vitrine-alta) e borda de 1,5px. A vitrine da Pokédex tem um degradê sutil de vitrine-alta para vitrine-baixa, com borda linha-forte. Sem sombras. Campo de texto tem borda lavanda-fraca (a linha some sobre a vitrine).

## Shapes

Blocos com 14px, vitrine com 18px, pílula para a sequência, cartas com 7px. Anéis (conic-gradient) para metas semanais e progresso de set.

## Components

### Buttons
- **Primary:** limão com texto noite, 52px, 700 17px, cantos de 14px.
- **Ghost:** transparente com borda de 1,5px em linha, 48px.

### Blocos de hábito
- Grade de 2 colunas, 84px de altura mínima, nome em cima e estado embaixo ("a fazer" / "feito"). Feito: fundo e borda limão, texto noite.
- Semanal: linha com anel `x/y` e "mais n até domingo".

### Cartas
- **Leque** no bloco da Pokédex: as 3 cartas mais recentes giradas (−12°, −2°, 10°).
- **Abertura:** cada carta nova começa virada (verso listrado com DIA, SEMANA ou REPETIDAS) e vira no toque; a da semana tem borda holo.
- **Coleção:** grade de 3 colunas; bolso vazio é um retângulo vitrine com o número da carta.

### Navigation
- Barra de 4 abas em Chakra Petch 13px; a ativa fica limão.

### Grade de 12 semanas
- Feito: quadrado limão. Falhou: fundo de perda com um risco diagonal rosa (a forma diz "falhou", não só a cor). Hoje: contorno branco.

### Avisos e toque
- Toast no rodapé, acima da barra; erro tem borda rosa e fica até o toque.
- Hover só com mouse (`@media (hover:hover)`); sem o cinza de toque do iOS nos blocos.

## Do's and Don'ts

### Do:
- **Do** mostrar a carta inteira, na proporção dela.
- **Do** usar o limão só para feito, ação e progresso.

### Don't:
- **Don't** voltar para pixel art, Pixelify ou o dourado da torre.
- **Don't** usar o holo fora do pacote da semana, das cartas raras e da barra da Pokédex.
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
- **Paleta do ícone no app inteiro** (escolhido 11/12/2026): preto, branco e cinzas em todas as telas; as outras telas só trocam de cor, sem mudar de estrutura. Sai o roxo-noite com verde-limão.

### iPhone na tela inicial (11/12/2026)

- **Barra de status preta sólida (`black`), aprovada depois de testada no iPhone.** Com a translúcida a barra de abas ficava fora do lugar (subia ou era cortada embaixo). Não voltar para `black-translucent`; detalhe em `docs/ARQUITETURA.md`.

### Direção anterior (até 10/12/2026, substituída)

O visual é o "L1 Apollo" do canvas de design (telas `M-*`): https://claude.ai/artifact/EMqnb19jYs5aef2X51kq2f

Pixel art com os sprites do 0x72 DungeonTileset II (CC0); cores e componentes do Apollo em `web/css/app.css`; fontes locais em `web/assets/fonts`. Os detalhes de implementação (fitas de sprite, cena de batalha, animações) estão em `docs/ARQUITETURA.md`.
