# Regras do Holo

Fonte da verdade da coleção. Os números moram em `internal/cards/balance.go`;
mudou lá, muda aqui no mesmo commit.

Hábitos viram cartas de Pokémon. Não há decisão de jogo: a coleção só reflete
os hábitos. Decidido com o usuário em 10/12/2026.

## Calendário

- O dia vira no horário `dayStart` (padrão **06:00**), no fuso `tz` (padrão
  `America/Sao_Paulo`). "Que dia é" sempre passa por `DayOf(instante)`.
- A semana começa na segunda.
- Frequência do hábito: `daily`, `days` (dias da semana fixos, 0 = domingo) ou
  `weekly` (X vezes por semana, de 1 a 6: 7 é o `daily`; decidido em 11/12/2026). Mudar a frequência ou arquivar cria uma versão
  a partir do dia; dias anteriores seguem a versão antiga.
- Todo hábito vale igual (não há esforço).

## Virada

A coleção começa vazia no dia em que é aberta pela primeira vez: os checks
antigos não dão carta. Não há como recomeçar a coleção pelo app (tirado em
11/12/2026, para não apagar por engano). A cada abertura do app, cada dia
que virou desde a última é resolvido, em ordem, e **gravado** (`pull`). Marcar
ou desmarcar um dia que já virou muda o histórico, mas não a coleção. Na tela
do hábito dá para corrigir qualquer dia que já passou pela grade de 12
semanas (decidido em 11/12/2026: esquecer de marcar acontece, mas a carta não
muda depois da virada).

- **Dia** (hábitos `daily` e `days` que valiam nele):
  - todos feitos: **ganha o pacote do dia, de 5 cartas** (era 1 até 11/12/2026:
    a 1 por dia a Pokédex levaria ~20 anos; com 5, ~80% em um ano);
  - faltou algum: **perde 1 carta** e a sequência zera;
  - nenhum hábito do dia: nada acontece e a sequência segue.
- **Semana** (resolvida no domingo, só para semanas que começaram depois da
  coleção; contam os hábitos `weekly` a semana inteira):
  - todos na meta: **ganha 1 carta** do pacote da semana;
  - algum abaixo da meta: **perde 1 carta** (a perda por vez que faltou durou
    um dia e saiu em 11/12/2026, a pedido; sem bônus de sequência);
  - nenhum semanal: nada.
- **Perder**: sorteia uma entre as cartas diferentes que o jogador tem, todas
  com a mesma chance, e tira uma cópia. Com a coleção vazia, só zera a sequência.
- **Repetidas**: quando uma carta chega a **3 repetidas** (4 cópias), as 3
  saem e viram **1 carta** nova (sorteada com os pesos do dia).
- **Sequência**: dias completos seguidos (a semana não entra).

## Pacotes

O pacote do dia tem **5 cartas** (`DayPackSize`); o da semana e o de
repetidas, **1 carta**. Cada carta: primeiro sorteia a faixa de raridade pelo peso,
depois uma carta da faixa, todas com a mesma chance. Faixa sem carta no
catálogo sai do sorteio. O sorteio usa semente do dia (`seed`).

| Faixa | Raridades do TCGdex (exemplos) | Pacote do dia | Pacote da semana |
|---|---|---|---|
| Comum | Common, None | 60% | 30% |
| Incomum | Uncommon | 25% | 30% |
| Rara | Rare, Rare Holo, Promo | 10% | 25% |
| Ultra rara | Double rare, Ultra Rare, Illustration rare, V/VMAX | 4% | 10% |
| Especial | Special illustration rare, Hyper rare, Secret Rare | 1% | 5% |

Raridade nova que o mapa (`cards.TierOf`) não conhece vira rara.

## Coleção

- **Catálogo**: todas as cartas do TCG físico no TCGdex com imagem (sem o TCG
  Pocket): 19.871 cartas em 153 sets, 1025 Pokémon. Em português quando a carta
  tem imagem em português, senão em inglês.
- **Progresso**: a Pokédex (Pokémon diferentes em alguma carta, de **1025**) é a
  meta; o álbum mostra cada set com quantas cartas diferentes o jogador tem.
- Ritmo: 1 carta por dia completo, menos as perdas. Completar tudo não é a
  meta; a Pokédex é.
