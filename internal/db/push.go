package db

import (
	"database/sql"
	"errors"
)

// PushKeys: o par VAPID e o último lembrete; ok falso se ainda não foi criado.
func PushKeys(q Querier) (public, private, sent string, ok bool, err error) {
	err = q.QueryRow("SELECT public, private, sent FROM push WHERE id = 1").Scan(&public, &private, &sent)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", false, nil
	}
	return public, private, sent, err == nil, err
}

func SavePushKeys(q Querier, public, private string) error {
	_, err := q.Exec("INSERT OR IGNORE INTO push(id, public, private) VALUES(1, ?, ?)", public, private)
	return err
}

func SetPushSent(q Querier, sent string) error {
	_, err := q.Exec("UPDATE push SET sent = ? WHERE id = 1", sent)
	return err
}

type PushSub struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func SavePushSub(q Querier, s PushSub) error {
	_, err := q.Exec(`INSERT INTO push_sub(endpoint, p256dh, auth) VALUES(?, ?, ?)
		ON CONFLICT(endpoint) DO UPDATE SET p256dh = excluded.p256dh, auth = excluded.auth`, s.Endpoint, s.Keys.P256dh, s.Keys.Auth)
	return err
}

func DeletePushSub(q Querier, endpoint string) error {
	_, err := q.Exec("DELETE FROM push_sub WHERE endpoint = ?", endpoint)
	return err
}

func PushSubs(q Querier) ([]PushSub, error) {
	rows, err := q.Query("SELECT endpoint, p256dh, auth FROM push_sub")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PushSub
	for rows.Next() {
		var s PushSub
		if err := rows.Scan(&s.Endpoint, &s.Keys.P256dh, &s.Keys.Auth); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
