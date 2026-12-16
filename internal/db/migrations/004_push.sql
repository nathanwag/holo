-- Notificação diária (Web Push). Fica fora do backup: a inscrição é do
-- aparelho e só vale com o par de chaves VAPID deste servidor.
CREATE TABLE push (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  public TEXT NOT NULL,
  private TEXT NOT NULL,
  sent TEXT NOT NULL DEFAULT ''      -- último lembrete enviado (RFC 3339)
);
CREATE TABLE push_sub (
  endpoint TEXT PRIMARY KEY,
  p256dh TEXT NOT NULL,
  auth TEXT NOT NULL
);
