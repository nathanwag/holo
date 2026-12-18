# Hábitos (repo `habit-hub`): instruções para agentes

Nome na tela desde 18/12/2026; antes era Holo (habit-idle). Por dentro (binário, CLI, serviço e pastas na Pi, `.local`, backups e módulo Go) o nome antigo continua, e os docs ainda usam "Holo (habit-idle)" para o app.

Lido pelo Claude Code (via `CLAUDE.md`) e pelo Codex.

## O que é

**Holo**: tracker de hábitos que vira uma coleção de cartas de Pokémon. Dia
completo dá um pacote de 5 cartas, dia incompleto tira uma; a meta é a Pokédex. Sem decisão
de jogo: a coleção só reflete os hábitos. Um usuário só. Uma notificação por
dia (Web Push no app da tela inicial, horário `remindAt`, padrão 22:00), que
vai mesmo com tudo marcado (decidido em 16/12/2026). O
repo no GitHub é `holo` (nome decidido em 10/12/2026); no código, no binário,
no serviço e nas pastas do servidor o nome continua `habit-idle`. (Até dez/2026 era
o Rasko, um jogo idle de torre; o git guarda.)

As regras estão em **`docs/regras.md`**, e os números delas em
`internal/cards/balance.go`. Mudou um, muda o outro no mesmo commit.

**App privado**: as imagens das cartas têm copyright da The Pokémon Company.
Nunca publicar o app nem prints com elas fora da rede privada/Tailscale.

**Repo público**: chame a máquina só de "servidor" (nada de modelo de
hardware, apelido SSH real, hostname ou usuário Linux). O deploy usa o apelido
SSH `servidor` (`DEPLOY_HOST` troca) e as units usam `@USER@`/`@HOME@`, que o
`install.sh` preenche. Commits com o e-mail noreply do GitHub (`git config
user.email` local), sem trailer `Claude-Session` e sem imagem de Pokémon
(sprites, prints). Decidido em 11/12/2026; o histórico do git foi reescrito
para tirar o que havia.

Sistema visual e decisões em `DESIGN.md` (raiz): leia antes de mexer na interface.

## Stack

Um binário Go, sem CGO, que roda no servidor (ver a skill
`homelab`).

- `cmd/habit-idle`: o executável (`HOST`, `PORT` padrão 3003,
  `HABIT_IDLE_DB` padrão `./data/habit-idle.db`).
- `internal/db`: SQLite (`modernc.org/sqlite`) com migrations embutidas em
  `migrations/*.sql`, aplicadas em ordem no `Open`. Migration aplicada não se
  edita: crie a próxima. `ReadAll`/`ReplaceAll` leem e trocam tudo
  numa transação (backup): tabela nova com dado do usuário entra
  no `ReplaceAll`.
- `internal/cards`: a coleção (virada, pacotes, resumo) e o catálogo embutido
  (`catalog.json.gz`). `internal/tcgdex` monta esse catálogo.
- `internal/server`: HTTP (`/api/*`) e os arquivos de `web/`.
- `web/`: telas em JS puro, sem build, embutidas no binário (`web/embed.go`).

## Comandos

```bash
go test ./...
go run ./cmd/habit-idle          # http://127.0.0.1:3003
go run ./cmd/habit-idle catalog  # baixa o catálogo do TCGdex para internal/cards/catalog.json.gz
HABIT_IDLE_DB=./data/demo.db go run ./cmd/habit-idle demo   # banco novo com 20 dias de dados (a 1ª abertura resolve as viradas)
```

## Deploy

`sh scripts/deploy.sh`: testa, compila para arm64, envia e roda
`deploy/install.sh` no servidor, que é idempotente: serviço `habit-idle` (porta
3003, dados em `~/data/habit-idle`; imagens de carta baixadas em `cards/` ao lado do banco), backup aos domingos 3h20 no
`homelab-backups` (`habit-idle backup <arquivo>`), Caddy em
`http://habit-idle.local` e Tailscale Serve na porta 3003 (a mesma do app). Os arquivos de
`deploy/` e os `.sh` ficam com LF (`.gitattributes`): o servidor não aceita CRLF.

## Modelo

- `check_log` nunca é apagado: cada marcar/desmarcar é uma linha com a hora.
  O estado atual de um hábito num dia é a última linha dele.
- `pull` guarda cada virada resolvida (carta ganha ou perdida, `seen` quando o
  jogador já viu). É gravado, não recalculado: o catálogo pode mudar e a
  coleção não pode. Ajustes `cardsStart` (início da coleção) e
  `resolvedThrough` (último dia resolvido) dizem onde a virada está.

## Coleção (`internal/cards`)

- `Resolve` é puro: recebe hábitos, checks, dias a resolver, a coleção atual e
  o catálogo e devolve os `Pull` novos; `Summarize` soma os pulls (cartas,
  Pokédex, sequência, sets). O servidor (`resolve` em `server/cards.go`) chama
  `Resolve` numa transação a cada `/api/state`. Teste pelo `Resolve`.
- Todo sorteio passa por `seed(...)`. Não use `rand` sem semente.
- Números só em `balance.go`. Mudou: atualize `docs/regras.md`.
- Imagens: `GET /api/cards/{id}/{low|high}` baixa do TCGdex na primeira vez e
  guarda em disco; o catálogo traz só a base da URL.

## API

`/api/today`, `/api/habits` (`GET`, `POST`), `PUT /api/habits/order` (`{ids}`, a ordem da Hoje), `/api/habits/{id}` (`GET` com
estatísticas de 12 semanas, `PUT`, `DELETE`), `PUT /api/checks`
(`{habitId, day, done}`; dia futuro dá 400) e `/api/settings` (`dayStart`
"HH:MM", padrão 06:00; `remindAt` padrão 22:00; `tz` padrão America/Sao_Paulo). O corpo de
criar e editar é um `core.Draft` (`Clean` normaliza e valida; `Apply`
passa por `core.Revise`, que cria versão a partir do dia).

Coleção: `GET /api/state` (resolve as viradas; hoje, Pokédex, sequência,
`unseen` com as cartas, as ganhas da mais comum para a mais rara), `PUT /api/seen`, `GET /api/collection` (sets e cartas
do jogador), `GET /api/cards/{id}/{low|high}` (imagem), `GET /api/pokedex` (os 1025 por
geração; nome só dos que tem), `GET /api/pokemon/{n}` (arte oficial do PokeAPI,
guardada como as cartas) e `/api/backup` (`GET` exporta tudo na
versão 2, `PUT` substitui tudo; só aceita a versão 2). Lembrete: `/api/push`
(`GET` chave VAPID, `POST`/`DELETE` inscrição, `POST /api/push/test`); como
funciona em `docs/ARQUITETURA.md`.

## Telas (`web/`)

Como as telas são montadas (rotas, `view(ctx)`, eventos, cartas, Pokédex, app shell no iPhone, CSS): `docs/ARQUITETURA.md`. Leia antes de mexer em `web/`.

## Verificar o app rodando

Localmente, com uma instância do demo (`HABIT_IDLE_DB=./data/demo.db`).
Nunca verifique no servidor.
