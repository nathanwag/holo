# Heróis

A aba Heróis (título `Esquadrão`) lista os heróis com poder, nível, pontos e se
estão no esquadrão (até 3) ou na reserva; mostra quem dá para recrutar depois
de um chefe e os bloqueados. O detalhe do herói compra pontos com moedas e dá
acesso ao equipamento.

## Sub-features

- `herois-recrutar` com recrutamento livre, `Escolha quem entra no grupo` lista os heróis de fora; escolher um o põe no grupo e no esquadrão.
- `herois-esquadrao` `No esquadrão` / `Na reserva` alterna; mínimo 1 e máximo 3, com aviso.
- `herois-bloqueados` imagens `Herói bloqueado: libera no andar <n>`.
- `heroi-comprar` `Comprar 1 ponto de <status> por <n> moedas` sobe o ponto, gasta moedas e encarece o próximo.
- `heroi-equipamento` slots `Arma`, `Armadura`, `Amuleto` levam a Itens (ver `itens.md`).

## How to get to it (user POV)

- Aba `Heróis` na barra `Principal`.
- `Fortalecer heróis` na tela do chefe.
- Card do herói em Hoje (`<nome> Nv <n>`) abre o detalhe; em Heróis, `Abrir <nome>` ou o nome.

## Driving it with agent-browser

Preconditions:

- `sh $V launch --demo`, Retorno coletado e o chefe 10 vencido (passos de `torre.md`): `api state` com `game.recruits` 1. Sem o chefe vencido não há recrutamento.

- **Recrutar.** `sh $V ab find role link click --name "Fortalecer heróis"` (ou a aba `Heróis`) e `sh $V ab wait --text "Esquadrão"`. Há `Escolha quem entra no grupo` com botões `Oren ATK ...`, `Brom HP ...`, `Rasko VEL ...`, `Lyra SORTE ...` e as imagens `Herói bloqueado: libera no andar 20`, `30`, `40`. `sh $V snap herois/01-recrutar`. `sh $V ab find role button click --name "Lyra SORTE"`: a escolha some e aparecem `Abrir Lyra` e dois botões `No esquadrão`. `api state`: `recruits` 0, `squad` `["kael","lyra"]`, Lyra no nível de Kael (16).
- **Esquadrão.** `sh $V ab click '[data-click="toggle"][data-id="kael"]'`: o de Kael vira `Na reserva`, `squad` `["lyra"]`. `sh $V ab click '[data-click="toggle"][data-id="lyra"]'`: aparece o aviso `O esquadrão precisa de pelo menos um herói` (`wait --text "pelo menos um herói"`) e nada muda. Devolva Kael (mesmo clique dele): `get attr '[data-click="toggle"][data-id="kael"]' aria-pressed` dá `true`. `sh $V snap herois/02-esquadrao`.
- **Comprar ponto.** `sh $V ab find role link click --name "Abrir Kael"` e `sh $V ab wait --text "STATUS"` (URL `#/heroi?id=kael`). `sh $V ab find role button click --name "Comprar 1 ponto de Ataque por 50 moedas"` e `sh $V ab wait --text "1 comprados"`. O botão vira `... por 58 moedas`. `sh $V snap herois/03-comprado` e `sh $V shot herois/03-comprado`.
- **Efeito gravado.** `sh $V api backup`: eventos `recruit`, `squad` e `{"kind":"buy","data":{"hero":"kael","stat":"atk"}}`. `api state`: moedas −50, `points[0]` +1, `bought[0]` 1, `costs[0]` 58, poder do herói maior.

## Gotchas

- Os botões de esquadrão de todos os heróis têm o mesmo nome (`No esquadrão` / `Na reserva`): use `[data-click="toggle"][data-id="<herói>"]`.
- `--name "Kael"` casa também com `Abrir Kael`; use `Abrir Kael` para o detalhe.
- O aviso de mínimo/máximo é um toast que some em ~2 s: espere por ele logo após o clique.
- Recrutar exige vencer o chefe do andar 10, 20, 30 ou 40, e o desafio é um por dia: a ordem torre → heróis importa no mesmo banco.
