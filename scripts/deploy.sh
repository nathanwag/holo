#!/bin/sh
# Compila para o servidor (arm64, sem CGO), envia e reinicia. Uso: sh scripts/deploy.sh
set -eu
cd "$(dirname "$0")/.."
go test ./...
mkdir -p bin/servidor
HOST=${DEPLOY_HOST:-servidor} # apelido SSH do servidor
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags=-s -o bin/servidor/habit-idle ./cmd/habit-idle
ssh "$HOST" "mkdir -p ~/apps/habit-idle/deploy"
scp -q bin/servidor/habit-idle "$HOST":~/apps/habit-idle/habit-idle.new
scp -q deploy/* "$HOST":~/apps/habit-idle/deploy/
ssh "$HOST" "sh ~/apps/habit-idle/deploy/install.sh && chmod +x ~/apps/habit-idle/habit-idle.new && mv ~/apps/habit-idle/habit-idle.new ~/apps/habit-idle/habit-idle && sudo systemctl restart habit-idle && sleep 1 && echo \"habit-idle no servidor: \$(systemctl is-active habit-idle)\""
