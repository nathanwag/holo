---
name: verify-habit-idle
description: Sobe uma instância descartável do Rasko (habit-idle) e dirige a interface web de verdade com o agent-browser, guardando prints, árvore de acessibilidade e o estado da API como prova. Use para confirmar que uma mudança funciona no app rodando (não só nos testes Go), reproduzir um bug de tela ou verificar uma feature do mapa em features/.
---

# Verificar o Rasko rodando

O app é um binário Go que serve a API (`/api/*`) e as telas em JS puro de
`web/` (rotas em hash: `#/`, `#/inicio`, `#/habitos`...). A superfície do
usuário é a web, pensada para celular. Não há login. Tudo passa pelo helper
`verify.sh` (Git Bash, a partir da raiz do repo):

```bash
V=.claude/skills/verify-habit-idle/verify.sh
```

Nunca dirija o servidor (`habit-idle.local`, Tailscale) nem o banco `./data/`: a
verificação usa sempre um banco novo em `.verify/scratch/<run>/`.

## Launch

```bash
sh $V launch --demo      # banco com 20 dias de hábitos e jogo começado (andar ~9, Kael)
sh $V launch             # banco vazio: o app abre em "Escolha seu herói"
sh $V launch --port 3110 # outra porta (padrão 3102; o dev do usuário usa 3002)
```

O `launch` compila `./cmd/habit-idle` no scratch, aplica as migrations (no
`Open`), roda o seed `demo` se pedido, sobe o servidor e só diz `pronto:`
quando `GET /api/state` devolve o JSON do jogo. Grava tudo em
`.verify/current` (`URL`, `SESSION`, `EVIDENCE`, `WINPID`, `DB`, `COMMIT`,
`SEED`); `sh $V env` mostra. Uma instância por vez por checkout: o `launch`
recusa se já houver uma viva ou se a porta estiver ocupada.

Mudou o código? `stop` e `launch` de novo: o binário é do momento do launch.

## Doctor

```bash
sh $V doctor
```

Só leitura. Confere processo vivo, que a porta é do binário deste run, que
`/api/state` responde, que o banco é o descartável e se o build é o código
atual (`+dirty` conta). Termina em `SAUDÁVEL` ou `NÃO DIRIJA ESTA INSTÂNCIA`.
Rode antes de dirigir e sempre que algo parecer estranho.

## Drive

`sh $V ab <comando>` é o `agent-browser` já com a sessão do run (`hiv-<run>`,
viewport 390×844). Leia `agent-browser skills get core` uma vez se não
conhece a ferramenta.

```bash
. ./.verify/current                       # traz $URL, $EVIDENCE...
sh $V ab open "$URL"
sh $V ab wait --text "Missões de hoje"
sh $V ab snapshot -i                      # refs @eN
sh $V ab find role button click --name "Marcar Meditar"
sh $V ab find role link click --name "Hábitos"   # barra "Principal": Hoje, Torre, Heróis, Hábitos, Ajustes
sh $V ab find label "NOME" fill "Ler 10 páginas"
sh $V ab get attr '[data-id="rasko"]' aria-pressed
```

Pegadas estáveis: nomes acessíveis (os botões de check são
`Marcar <hábito>` / `Desmarcar <hábito>`, o anel é a imagem
`<n> de <m> missões feitas hoje`), rótulos de campo, textos de botão e as
rotas em hash. Os mapas de cada feature estão em `features/README.md`.

Armadilhas gerais:

- `--name` do `find role` casa por trecho: `--name "Rasko"` pega o card do
  herói antes de `Começar com Rasko`. Use o nome inteiro ou um trecho único.
- `wait --text` só vê texto visível, não `aria-label`: o anel mostra `2/5`.
- O snapshot não mostra `aria-pressed`: leia com `get attr`.
- `confirm()` (apagar hábito, recomeçar a torre, importar backup) trava a
  página até `sh $V ab dialog accept` (ou `dismiss`).
- Listas vazias saem como `null` no `api backup` (`"habits": null`): conte
  com `len(x or [])`.
- Hoje e Torre se redesenham a cada 30 s e o fôlego cai em tempo real: refs
  envelhecem; compare fôlego como "subiu/está explorando", não por igualdade.
- O seed `demo` deixa a última visita 10 h atrás: o primeiro `open` cai em
  `#/retorno`, não em Hoje.

## Evidence

```bash
sh $V snap hoje/01-antes       # URL + árvore de acessibilidade em $EVIDENCE/hoje/01-antes.aria.txt
sh $V shot hoje/01-antes       # print em $EVIDENCE/hoje/01-antes.png
sh $V api state > "$EVIDENCE/hoje/03-api-state.json"   # estado que o motor recalculou
sh $V api backup > "$EVIDENCE/hoje/04-backup.json"     # tudo gravado: hábitos, check_log, eventos
```

Provas ficam em `.verify/evidence/<run>/<feature>/` (gitignored) e
sobrevivem ao `stop`. Use `shot`/`snap`, não `ab screenshot <caminho
relativo>`: o agent-browser ignora caminho relativo e salva numa pasta
temporária dele.

Padrão de prova:

- Faça o caminho do usuário na tela; não poste em `/api/*` para montar o
  estado que você quer provar (a API só serve para **ler** o efeito).
- Guarde o antes, a ação e o depois, não só a tela final.
- Confira o efeito gravado além do visível: `api backup` mostra a linha nova
  de `checks` (com a hora) ou de `events`; `api state` mostra o que o motor
  recalculou.
- Nada de mock: o app não fala com nada externo.

## Cleanup

```bash
sh $V stop
```

Fecha a sessão do browser, mata só o PID gravado em `.verify/current` (o que
ouvia a porta e roda o binário do scratch), apaga `.verify/scratch/<run>` e
`.verify/current`. Não toca em `.verify/evidence/`. Rode também depois de
qualquer tentativa que falhou. Nunca mate por nome (`habit-idle.exe` pode ser
o dev do usuário na 3002).

## Mapa de features

`features/README.md` é o índice e as convenções; um arquivo por feature com o
roteiro. Mudou uma tela? Atualize o arquivo dela no mesmo commit.
