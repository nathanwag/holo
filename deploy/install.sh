#!/bin/sh
# Roda no servidor a cada deploy: serviço, backup semanal, Caddy, nome .local e
# Tailscale. Idempotente.
set -eu
APP=habit-idle
PORT=3003
TS_PORT=3003  # mesma porta do app (regra do homelab)
SRC="$HOME/apps/$APP/deploy"

mkdir -p "$HOME/data/$APP"
install -m 755 "$SRC/backup.sh" "$HOME/apps/$APP/backup.sh"

# As units vêm com @USER@ e @HOME@: o usuário do servidor não fica no repo.
changed=0
tmp=$(mktemp)
for unit in $APP.service $APP-backup.service $APP-backup.timer; do
  sed -e "s|@USER@|$(id -un)|g" -e "s|@HOME@|$HOME|g" "$SRC/$unit" > "$tmp"
  if ! cmp -s "$tmp" "/etc/systemd/system/$unit"; then
    sudo install -m 644 "$tmp" "/etc/systemd/system/$unit"
    changed=1
  fi
done
rm -f "$tmp"
[ "$changed" = 1 ] && sudo systemctl daemon-reload
sudo systemctl enable -q $APP.service
sudo systemctl enable -q --now $APP-backup.timer

if ! grep -q "^$APP.local$" /etc/avahi/aliases; then
  echo "$APP.local" | sudo tee -a /etc/avahi/aliases >/dev/null
fi

if ! grep -q "http://$APP.local" /etc/caddy/Caddyfile; then
  printf '\nhttp://%s.local {\n\treverse_proxy 127.0.0.1:%s\n}\n' "$APP" "$PORT" | sudo tee -a /etc/caddy/Caddyfile >/dev/null
  sudo systemctl reload caddy
fi

# Casa o endereço, não ":porta": o status também lista o destino 127.0.0.1:$PORT.
if ! sudo tailscale serve status | grep -q "ts\.net:$TS_PORT "; then
  sudo tailscale serve --bg --https=$TS_PORT http://127.0.0.1:$PORT
fi
