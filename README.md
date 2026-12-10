<p align="center">
  <img src="web/assets/icons/icon-512.png" width="112" alt="">
</p>

<h1 align="center">Rasko</h1>

<p align="center">
  Tracker de hábitos que vira uma coleção de cartas: dia cumprido ganha uma
  carta, dia falhado perde uma.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-sem_CGO-00add8?logo=go&logoColor=white" alt="Go, sem CGO">
  <img src="https://img.shields.io/badge/SQLite-embutido-003b57?logo=sqlite&logoColor=white" alt="SQLite embutido">
  <img src="https://img.shields.io/badge/Linux arm64-c51a4a?logo=linux&logoColor=white" alt="Linux arm64">
  <img src="https://img.shields.io/badge/JS_puro-sem_build-ffc53d" alt="JavaScript puro, sem build">
  <a href="LICENSE.md"><img src="https://img.shields.io/badge/licen%C3%A7a-PolyForm_Noncommercial-blue" alt="Licença PolyForm Noncommercial"></a>
</p>

O Rasko é um app web que você instala na Tela de Início do celular. Você marca
os hábitos do dia; na virada, o dia vira uma carta de Pokémon do TCG ganha (se
cumpriu tudo) ou perdida (se faltou algo). A meta é completar a Pokédex.

## O que ele faz

- **Dia completo, uma carta.** Todos os hábitos do dia feitos até a virada (06:00)
  dão um pacote de 1 carta, sorteada por raridade: comum sai muito, ilustração
  especial é raríssima. Faltou um, você perde uma carta da coleção.
- **Semanais têm meta própria.** Hábitos "X vezes por semana" contam na semana:
  meta batida no domingo dá uma carta com mais chance de ser rara; não batida,
  perde uma.
- **Sem decisões de jogo.** Não há loja, herói nem escolha: a coleção só
  reflete os hábitos. Três repetidas viram um pacote novo sozinhas.
- **Álbum.** A Pokédex (de 1025) e todos os sets do TCG, com quantas cartas
  você tem de cada.
- **Seus dados ficam com você.** Um binário com SQLite, rodando na sua máquina.
  Backup em `.json` pela tela de Ajustes.

As regras completas, com todos os números, estão em
[`docs/regras.md`](docs/regras.md).

## Como funciona

```mermaid
flowchart LR
  subgraph Celular
    app["Rasko instalado<br/>JS puro, sem build"]
  end
  subgraph Servidor["servidor (ou qualquer máquina)"]
    bin["habit-idle<br/>Go, porta 3002"]
    db[("SQLite<br/>hábitos, checks, viradas")]
    cat["catálogo de cartas<br/>internal/cards"]
  end
  tcgdex["TCGdex<br/>imagens das cartas"]

  app -- "PUT /api/checks" --> bin
  app -- "GET /api/state" --> bin
  bin <--> db
  bin --> cat
  bin -- "1ª vez de cada carta" --> tcgdex
```

O catálogo (nomes, sets e raridades de cerca de 20 mil cartas, do
[TCGdex](https://tcgdex.dev)) vai embutido no binário. A cada abertura, os dias
que viraram são resolvidos e gravados. A imagem de uma carta é baixada do TCGdex
só quando você a ganha, e fica guardada ao lado do banco.

Tudo vai num binário só: a interface (`web/`) é embutida com `go:embed` e as
migrations do banco são aplicadas na abertura.

## Instalação

Você precisa do [Go](https://go.dev/dl/) (versão em `go.mod`).

```bash
go run ./cmd/habit-idle   # http://127.0.0.1:3002
```

| Variável | Padrão | O quê |
|---|---|---|
| `HOST` | `127.0.0.1` | interface de rede; use `0.0.0.0` para abrir na rede |
| `PORT` | `3002` | porta HTTP |
| `HABIT_IDLE_DB` | `./data/habit-idle.db` | arquivo do banco |

Para rodar num servidor (ou outro Linux arm64), compile sem CGO e copie o
binário:

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags=-s -o bin/habit-idle ./cmd/habit-idle
```

O [`scripts/deploy.sh`](scripts/deploy.sh) faz isso e roda o
[`deploy/install.sh`](deploy/install.sh) no servidor (host SSH `servidor`): serviço
systemd, backup semanal e proxy. Ajuste os caminhos para a sua máquina.

**No iPhone:** abra o endereço no Safari, toque em **Compartilhar › Adicionar à
Tela de Início** e abra o Rasko pelo ícone.

## Desenvolvimento

```bash
go test ./...                                                 # testes
go run ./cmd/habit-idle                                       # servidor local
HABIT_IDLE_DB=./data/demo.db go run ./cmd/habit-idle demo     # banco novo com 20 dias de dados
go run ./cmd/habit-idle catalog                               # baixa de novo o catálogo do TCGdex
go run ./scripts/icon                                         # regera os ícones do app
```

Os números da coleção ficam em
[`internal/cards/balance.go`](internal/cards/balance.go). Mudou um, atualize o
[`docs/regras.md`](docs/regras.md).

## Licença

[PolyForm Noncommercial 1.0.0](LICENSE.md). Pode usar, estudar, modificar,
fazer fork e compartilhar à vontade, desde que sem fins comerciais e mantendo
o aviso de copyright. Pra uso comercial, fale comigo.

Pokémon e as imagens das cartas são da Nintendo, Creatures, GAME FREAK e The
Pokémon Company; este projeto não tem ligação com elas e é para uso pessoal.
Os dados do catálogo vêm do [TCGdex](https://github.com/tcgdex/cards-database)
(MIT). A arte pixel é do [0x72 DungeonTileset II](https://0x72.itch.io/dungeontileset-ii)
(CC0). As fontes em `web/assets/fonts/` (Inter e Pixelify Sans) seguem a
[SIL Open Font License 1.1](https://openfontlicense.org).
