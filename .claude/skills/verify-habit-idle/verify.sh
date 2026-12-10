#!/usr/bin/env bash
# Sobe, confere, dirige e derruba uma instância descartável do habit-idle para
# verificação. Rode no Git Bash, a partir da raiz do repo:
#   sh .claude/skills/verify-habit-idle/verify.sh launch [--demo] [--port N]
#   sh .claude/skills/verify-habit-idle/verify.sh doctor
#   sh .claude/skills/verify-habit-idle/verify.sh ab <comando do agent-browser...>
#   sh .claude/skills/verify-habit-idle/verify.sh shot <feature>/<nome>   # screenshot nas provas
#   sh .claude/skills/verify-habit-idle/verify.sh snap <feature>/<nome>   # árvore de acessibilidade nas provas
#   sh .claude/skills/verify-habit-idle/verify.sh api <caminho>           # GET /api/<caminho> (JSON)
#   sh .claude/skills/verify-habit-idle/verify.sh stop
# Estado da instância em .verify/current; banco e binário em .verify/scratch/<run>;
# provas em .verify/evidence/<run> (sobrevivem ao stop).
set -u
export PATH="/c/Program Files/nodejs:/c/Program Files/Go/bin:$PATH"

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "rode dentro do repo habit-idle" >&2; exit 2; }
cd "$ROOT" || exit 2
CUR=.verify/current

die() { echo "ERRO: $*" >&2; exit 1; }
load() { [ -f "$CUR" ] || die "nenhuma instância de verificação (rode launch)"; . "./$CUR"; }
port_owner() { netstat -ano | awk -v p=":$1" '$2 ~ p"$" && $4 == "LISTENING" {print $5; exit}'; }
exe_of() { powershell -NoProfile -Command "(Get-Process -Id $1 -ErrorAction SilentlyContinue).Path" 2>/dev/null | tr -d '\r'; }
alive() { tasklist //FI "PID eq $1" //NH 2>/dev/null | grep -q "$1"; }

cmd_launch() {
  local demo=0 port=3102
  while [ $# -gt 0 ]; do
    case "$1" in
      --demo) demo=1 ;;
      --port) port=$2; shift ;;
      *) die "opção desconhecida: $1" ;;
    esac
    shift
  done
  if [ -f "$CUR" ]; then
    . "./$CUR"
    alive "$WINPID" && die "já existe instância $RUN_ID na porta $PORT (PID $WINPID): use-a ou rode stop"
    echo "aviso: .verify/current antigo (PID $WINPID morto); limpando o scratch dele"
    rm -rf ".verify/scratch/$RUN_ID" "$CUR"
  fi
  [ -n "$(port_owner "$port")" ] && die "porta $port ocupada por PID $(port_owner "$port"): escolha outra com --port"

  RUN_ID=$(date +%Y%m%d-%H%M%S)
  local scratch=".verify/scratch/$RUN_ID" ev="$ROOT/.verify/evidence/$RUN_ID"
  mkdir -p "$scratch" "$ev"
  local bin="$scratch/habit-idle.exe" db="$ROOT/$scratch/db/habit-idle.db"
  go build -o "$bin" ./cmd/habit-idle || die "go build falhou"
  local commit; commit=$(git rev-parse --short HEAD)
  [ -n "$(git status --porcelain -- cmd internal web go.mod go.sum)" ] && commit="$commit+dirty"

  if [ "$demo" = 1 ]; then
    HABIT_IDLE_DB="$db" "./$bin" demo || die "seed demo falhou"
  fi
  HABIT_IDLE_DB="$db" HOST=127.0.0.1 PORT="$port" "./$bin" >"$scratch/server.log" 2>&1 &
  local mpid=$!

  local url="http://127.0.0.1:$port/" i
  for i in $(seq 1 50); do
    curl -fsS "${url}api/state" 2>/dev/null | grep -q '"unseen"' && break
    sleep 0.2
  done
  curl -fsS "${url}api/state" 2>/dev/null | grep -q '"unseen"' || { cat "$scratch/server.log"; kill "$mpid" 2>/dev/null; die "servidor não respondeu /api/state"; }
  # O PID do Git Bash ($!) nem sempre é o do Windows: o que vale é quem ouve a
  # porta, desde que seja o binário deste run.
  local winpid; winpid=$(port_owner "$port")
  [ "$(exe_of "$winpid")" = "$(cygpath -w "$ROOT/$bin")" ] || die "porta $port não é do binário deste run (PID $winpid: $(exe_of "$winpid"))"

  cat >"$CUR" <<EOF
RUN_ID=$RUN_ID
PORT=$port
URL=$url
WINPID=$winpid
DB='$db'
COMMIT=$commit
SEED=$([ "$demo" = 1 ] && echo demo || echo vazio)
SESSION=hiv-$RUN_ID
EVIDENCE=$ev
EOF
  agent-browser --session "hiv-$RUN_ID" set viewport 390 844 >/dev/null 2>&1
  echo "pronto: $url (PID $winpid, seed $( [ "$demo" = 1 ] && echo demo || echo vazio), build $commit)"
  echo "sessão do browser: hiv-$RUN_ID   provas: $ev"
}

cmd_doctor() {
  load
  local ok=1 head
  echo "run $RUN_ID  url $URL  seed $SEED  build $COMMIT"
  if alive "$WINPID"; then echo "ok   processo $WINPID vivo"; else echo "FALHA processo $WINPID morto"; ok=0; fi
  local owner; owner=$(port_owner "$PORT")
  if [ "$owner" = "$WINPID" ] && exe_of "$WINPID" | grep -q "scratch.$RUN_ID"; then echo "ok   porta $PORT é nossa ($(exe_of "$WINPID"))"; else echo "FALHA porta $PORT pertence a '${owner:-ninguém}'"; ok=0; fi
  if curl -fsS "${URL}api/state" 2>/dev/null | grep -q '"unseen"'; then echo "ok   /api/state responde"; else echo "FALHA /api/state"; ok=0; fi
  if [ -f "$DB" ]; then echo "ok   banco descartável em $DB"; else echo "FALHA banco $DB não existe"; ok=0; fi
  head=$(git rev-parse --short HEAD)
  [ -n "$(git status --porcelain -- cmd internal web go.mod go.sum)" ] && head="$head+dirty"
  if [ "$head" = "$COMMIT" ]; then echo "ok   build = código atual ($head)"
  else echo "AVISO build $COMMIT, código agora $head: rode stop + launch para testar o código novo"; fi
  [ "$ok" = 1 ] && echo "SAUDÁVEL" || { echo "NÃO DIRIJA ESTA INSTÂNCIA"; exit 1; }
}

cmd_ab() { load; agent-browser --session "$SESSION" "$@"; }

# O agent-browser ignora caminho relativo (salva numa pasta temporária dele):
# shot/snap sempre gravam com caminho absoluto dentro de $EVIDENCE.
cmd_shot() {
  load; [ -n "${1:-}" ] || die "uso: shot <feature>/<nome>"
  mkdir -p "$(dirname "$EVIDENCE/$1")"
  agent-browser --session "$SESSION" screenshot "$EVIDENCE/$1.png"
}
cmd_snap() {
  load; [ -n "${1:-}" ] || die "uso: snap <feature>/<nome>"
  mkdir -p "$(dirname "$EVIDENCE/$1")"
  { agent-browser --session "$SESSION" get url; agent-browser --session "$SESSION" snapshot; } >"$EVIDENCE/$1.aria.txt"
  echo "salvo $EVIDENCE/$1.aria.txt"
}
cmd_api() { load; curl -fsS "${URL}api/${1:-state}"; }

cmd_stop() {
  load
  agent-browser --session "$SESSION" close >/dev/null 2>&1
  if alive "$WINPID"; then taskkill //PID "$WINPID" //F >/dev/null && echo "parado PID $WINPID"; fi
  # O Windows solta o arquivo do SQLite um instante depois do taskkill.
  local i
  for i in $(seq 1 25); do
    rm -rf ".verify/scratch/$RUN_ID" 2>/dev/null && [ ! -e ".verify/scratch/$RUN_ID" ] && break
    sleep 0.2
  done
  [ -e ".verify/scratch/$RUN_ID" ] && echo "aviso: .verify/scratch/$RUN_ID não saiu (arquivo em uso)"
  rm -f "$CUR"
  echo "limpo. provas mantidas em $EVIDENCE"
}

case "${1:-}" in
  launch) shift; cmd_launch "$@" ;;
  doctor) cmd_doctor ;;
  ab) shift; cmd_ab "$@" ;;
  shot) shift; cmd_shot "$@" ;;
  snap) shift; cmd_snap "$@" ;;
  api) shift; cmd_api "$@" ;;
  stop) cmd_stop ;;
  env) load; cat "$CUR" ;;
  *) echo "uso: verify.sh launch [--demo] [--port N] | doctor | env | ab <args> | shot <f/nome> | snap <f/nome> | api <caminho> | stop" >&2; exit 2 ;;
esac
