package db

import "habit-idle/internal/cards"

// Pull: a virada gravada. Seen: o jogador já viu na abertura do app.
type Pull struct {
	cards.Pull
	Seen bool `json:"seen"`
}

func AddPull(q Querier, p Pull) error {
	_, err := q.Exec("INSERT INTO pull(day, kind, card, delta, seen) VALUES(?, ?, ?, ?, ?)", p.Day, p.Kind, p.Card, p.Delta, p.Seen)
	return err
}

func Pulls(q Querier) ([]Pull, error) {
	rows, err := q.Query("SELECT day, kind, card, delta, seen FROM pull ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Pull
	for rows.Next() {
		var p Pull
		if err := rows.Scan(&p.Day, &p.Kind, &p.Card, &p.Delta, &p.Seen); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func SeeAllPulls(q Querier) error {
	_, err := q.Exec("UPDATE pull SET seen = 1 WHERE seen = 0")
	return err
}

// ResetCards apaga a coleção; hábitos e checks ficam.
func ResetCards(q Querier) error {
	if _, err := q.Exec("DELETE FROM pull"); err != nil {
		return err
	}
	_, err := q.Exec("DELETE FROM setting WHERE key IN ('cardsStart', 'resolvedThrough')")
	return err
}
