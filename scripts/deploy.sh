#!/bin/sh
# Compila para o servidor (arm64, sem CGO), envia e reinicia. Uso: sh scripts/deploy.sh
set -eu
cd "$(dirname "$0")/.."
go test ./...
mkdir -p bin/servidor
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags=-s -o bin/servidor/habit-idle ./cmd/habit-idle
ssh servidor "mkdir -p ~/apps/habit-idle/deploy"
scp -q bin/servidor/habit-idle servidor:~/apps/habit-idle/habit-idle.new
scp -q deploy/* servidor:~/apps/habit-idle/deploy/
ssh servidor "sh ~/apps/habit-idle/deploy/install.sh && chmod +x ~/apps/habit-idle/habit-idle.new && mv ~/apps/habit-idle/habit-idle.new ~/apps/habit-idle/habit-idle && sudo systemctl restart habit-idle && sleep 1 && echo \"habit-idle no servidor: \$(systemctl is-active habit-idle)\""
