---
name: Rasko
description: Tracker de hábitos que vira jogo idle de torre, em pixel art escura com dourado.
colors:
  ouro: "#e8c170"
  ouro-escuro: "#8c6f35"
  noite: "#090a14"
  ardosia: "#151d28"
  ardosia-funda: "#10141f"
  linha: "#202e37"
  linha-forte: "#394a50"
  pergaminho: "#ebede9"
  nevoa: "#a8b5b2"
  nevoa-fraca: "#7f8d8a"
  verde-bom: "#75a743"
  vermelho-ruim: "#cf573c"
  ambar-aviso: "#de9e41"
  atk: "#cf573c"
  def: "#73bed3"
  hp: "#75a743"
  vel: "#de9e41"
  sor: "#df84a5"
typography:
  display:
    fontFamily: "Pixelify Sans, monospace"
    fontSize: "26px"
    fontWeight: 400
  title:
    fontFamily: "Pixelify Sans, monospace"
    fontSize: "18px"
    fontWeight: 500
  body:
    fontFamily: "Inter, system-ui, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.4
  label:
    fontFamily: "Pixelify Sans, monospace"
    fontSize: "12px"
    fontWeight: 400
    letterSpacing: "1px"
rounded:
  pixel: "4px"
  celula: "2px"
spacing:
  tela: "14px"
  pilha: "12px"
components:
  botao-primario:
    backgroundColor: "{colors.ouro}"
    textColor: "{colors.noite}"
    typography: "{typography.title}"
    height: "52px"
  botao-fantasma:
    backgroundColor: "{colors.noite}"
    textColor: "{colors.pergaminho}"
    rounded: "{rounded.pixel}"
    height: "48px"
  carta:
    backgroundColor: "{colors.ardosia}"
    textColor: "{colors.pergaminho}"
    rounded: "{rounded.pixel}"
  campo:
    backgroundColor: "{colors.ardosia}"
    textColor: "{colors.pergaminho}"
    rounded: "{rounded.pixel}"
    height: "46px"
    padding: "0 12px"
---

# Design System: Rasko

## Overview

**Creative North Star: "A torre do esquadrão à noite"**

Pixel art de masmorra sobre fundo quase preto, com dourado como única cor de ação. É o "L1 Apollo" do canvas de design (telas `M-*`): https://claude.ai/artifact/EMqnb19jYs5aef2X51kq2f. Os sprites são do 0x72 DungeonTileset II (CC0), sempre pixelados; a interface imita o jogo com bordas de 2px, cantos quase retos e títulos em fonte de pixel, mas o texto corrido fica em Inter para ler bem. App de celular, uma coluna de até 480px.

**Key Characteristics:**
- Tema escuro único (paleta Apollo).
- Dourado só para ação, item ativo e progresso.
- Pixelify Sans em títulos, botões e rótulos; Inter no texto.
- Bordas de 2px e cantos de 4px; nada de raio grande.
- Sprites 0x72 com `image-rendering: pixelated`.

## Colors

Noite azulada com superfícies de ardósia e um dourado quente; as cores de status vêm do jogo. Os valores vivem em `web/css/app.css`.

### Primary
- **Ouro** (ouro, ouro-escuro): botão principal (com a sombra de 4px em ouro escuro que dá o volume de botão de jogo), aba ativa, checkbox marcado e dia feito na grade.

### Neutral
- **Noite** (noite): fundo e texto sobre o dourado.
- **Ardósia** (ardosia, ardosia-funda): cartas, campos, cabeçalho fixo e barra de baixo.
- **Linhas** (linha, linha-forte): bordas de carta e de campo.
- **Pergaminho** (pergaminho): texto principal; **névoa** (nevoa, nevoa-fraca) o secundário e o placeholder.
- **Estado**: verde-bom, vermelho-ruim e ambar-aviso.

### Named Rules
**A Regra das Cores de Status.** ATK, DEF, HP, VEL e SOR têm cor fixa (atk, def, hp, vel, sor) e só aparecem para esses status.

## Typography

**Display Font:** Pixelify Sans (com monospace)
**Body Font:** Inter (com system-ui)

**Character:** a fonte de pixel dá o tom de jogo em títulos e botões; Inter carrega números longos e descrições. Fontes locais em `web/assets/fonts`.

### Hierarchy
- **Display** (400, 26px): título das telas principais.
- **Title** (500, 18–20px): título das telas internas, números de status, botão principal (19px).
- **Body** (400, 14px/1.4; 16px em campos): texto e listas.
- **Label** (400, 12–13px, 1px de espaçamento): rótulos de seção e de campo, em névoa.

## Layout

Coluna única de até 480px, centralizada, com 14px de margem lateral e 12px entre blocos. Cabeçalho fixo no topo (respeita `safe-area-inset-top`, para o modo tela cheia no iPhone) e barra de 5 abas fixa embaixo. Grades de 3, 4 e 7 colunas usam `minmax(0,1fr)`. Alvos de toque de 44px.

## Elevation & Depth

Plano, como um jogo 2D: profundidade por borda de 2px e por tom de ardósia. A única "sombra" é a do botão principal, um degrau sólido de 4px em ouro escuro, sem desfoque.

## Shapes

Cantos de 4px (2px nas células da grade), bordas de 2px, quadrados sem raio no checkbox e no interruptor. Tudo deve parecer desenhado em pixels.

## Components

### Buttons
- **Primary:** dourado com texto noite, 52px de altura, Pixelify 19px, borda de 2px e degrau de 4px em ouro escuro; hover clareia.
- **Small:** 40px, sem degrau.
- **Danger:** vermelho com texto pergaminho e degrau vermelho escuro.
- **Ghost:** transparente com borda de 2px em linha-forte, 48px.

### Cards / Containers
- **Corner Style:** 4px.
- **Background:** ardósia, borda de 2px em linha.
- **Listas** dentro da carta: linhas de 52px separadas por 1px.

### Inputs / Fields
- **Style:** ardósia, borda de 2px em linha-forte, 46px, 16px de texto.
- **Focus:** a borda vira dourada.
- **Segmentado e dias da semana:** botões encostados; o ativo fica dourado.

### Navigation
- Barra de 5 abas em Pixelify 14px; a aba ativa fica dourada.

### Grade de 12 semanas
Sete linhas de dias; feito em dourado, perdido em vermelho escuro, hoje com contorno pergaminho.

### Cena da torre
Sprites 0x72 em fitas de 8 quadros 16×28 (0–3 correndo, 4–7 parado), em escala 2× ou 3×; armas desenhadas à mão e animações em CSS, desligadas com `prefers-reduced-motion`. Detalhes em `docs/ARQUITETURA.md`.

## Do's and Don'ts

### Do:
- **Do** manter sprites com `image-rendering: pixelated` e escala inteira.
- **Do** usar dourado só para ação e progresso.

### Don't:
- **Don't** usar raio grande, sombra desfocada ou gradiente.
- **Don't** usar as cores de status fora dos status.

## Decisões

O que o usuário aprovou e rejeitou, com a data. Siga sem perguntar de novo; decisão nova entra aqui na hora.

### Direção

O visual é o "L1 Apollo" do canvas de design (telas `M-*`): https://claude.ai/artifact/EMqnb19jYs5aef2X51kq2f

Pixel art com os sprites do 0x72 DungeonTileset II (CC0); cores e componentes do Apollo em `web/css/app.css`; fontes locais em `web/assets/fonts`. Os detalhes de implementação (fitas de sprite, cena de batalha, animações) estão em `docs/ARQUITETURA.md`.
