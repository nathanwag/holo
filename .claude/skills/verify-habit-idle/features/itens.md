# Itens

Escolher um slot no detalhe do herói abre a lista dos itens daquele tipo
(raros primeiro), com equipar, tirar, refinar (juntando dois iguais) e vender.

## Sub-features

- `itens-listar` lista do slot com nome, raridade, atributos, andar e dono.
- `itens-equipar` `Equipar` põe o item no herói e volta ao detalhe; o poder sobe.
- `itens-tirar` `Tirar` devolve o item ao inventário.
- `itens-refinar` `Refinar` funde com um igual livre: fica um item `+1`.
- `itens-vender` `Vender · <n>` remove o item e soma as moedas, sem confirmação.

## How to get to it (user POV)

- Heróis → `Abrir <herói>` → `Arma`, `Armadura` ou `Amuleto` (slot vazio: `Arma vazio · toque para escolher ›`; ocupado: o nome do item).
- Não há outra entrada: a rota `#/itens` sem herói mostra o inventário sem `Equipar`, mas nenhum link leva a ela.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`, Retorno coletado. O seed tem 19 itens livres; armas: `Espada rúnica` (rara, id 19), quatro `Cajado de pinho` (ids 3, 4, 7, 8) e `Espada curta` (id 16). Kael sem nada equipado. Conferir com `sh $V api state` (`game.items`).

- **Lista.** `sh $V ab find role link click --name "Abrir Kael"`, `sh $V ab wait --text "STATUS"`, `sh $V ab find role link click --name "Arma vazio"` e `sh $V ab wait --text "Arma · Kael"`. URL `#/itens?hero=kael&slot=arma`; `Espada rúnica` primeiro (rara), cada item com `Equipar`, `Vender · <n>` e, nos cajados, `Refinar`. `sh $V snap itens/01-lista`.
- **Equipar.** `sh $V ab click '[data-click="equip"][data-id="19"]'` e `sh $V ab wait --text "STATUS"`. Volta a `#/heroi?id=kael`; o slot de arma vira o link `Espada rúnica rara · ATK +8 · DEF +3 ›`. `api state`: `equip` `{"arma":19}`, poder de Kael sobe 110 (1.170 → 1.280 depois da compra do `herois.md`). `sh $V shot itens/02-equipado`.
- **Tirar.** `sh $V ab find role link click --name "Espada rúnica rara"`, `sh $V ab click '[data-click="unequip"][data-id="19"]'` e `sh $V ab wait '[data-click="equip"][data-id="19"]'`. Fica na lista; `equip` vazio e o poder volta.
- **Refinar.** `sh $V ab get attr '[data-click="refine"][data-id="3"]' data-with` (o par, ex. `4`), `sh $V ab click '[data-click="refine"][data-id="3"]'` e `sh $V ab wait --text "Refinado"`. Aparece `Cajado de pinho +1`; o item 4 some. `sh $V snap itens/03-refinado` e `sh $V shot itens/03-refinado`.
- **Vender.** `sh $V ab click '[data-click="sell"][data-id="16"]'`. `Espada curta` some; moedas +19.
- **Efeito gravado.** `sh $V api backup`: eventos `equip` (`hero kael, item 19`), `unequip`, `refine` (`item 3, with 4`) e `sell` (`item 16`). `api state`: item 3 com `refine` 1, itens 4 e 16 fora da lista.

## Gotchas

- Todos os botões têm o mesmo nome por item (`Equipar`, `Refinar`, `Vender · 19`): use `[data-click="<ação>"][data-id="<id>"]` com o id do `api state`.
- Slot ocupado perde o rótulo `Arma`: o link passa a ter só o nome do item.
- `Vender` não pede confirmação: o clique já é definitivo.
- O toast `Refinado!` some em ~2 s.
