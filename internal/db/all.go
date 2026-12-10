package db

import (
	"database/sql"

	"habit-idle/internal/core"
)

// All: tudo o que está gravado. O recálculo do jogo e o backup partem disso.
type All struct {
	Settings map[string]string
	Habits   []core.Habit
	Touches  []core.Touch
	Events   []core.Event
}

// ReadAll lê tudo numa transação, para o recálculo ver um momento só.
// As listas vazias vêm como [] (o backup não exporta null).
func ReadAll(d *sql.DB) (All, error) {
	a := All{Habits: []core.Habit{}, Touches: []core.Touch{}, Events: []core.Event{}}
	err := InTx(d, func(tx *sql.Tx) error {
		var err error
		if a.Settings, err = Settings(tx); err != nil {
			return err
		}
		hs, err := Habits(tx)
		if err != nil {
			return err
		}
		ts, err := CheckLog(tx)
		if err != nil {
			return err
		}
		es, err := Events(tx)
		if err != nil {
			return err
		}
		a.Habits = append(a.Habits, hs...)
		a.Touches = append(a.Touches, ts...)
		a.Events = append(a.Events, es...)
		return nil
	})
	return a, err
}

// ReplaceAll apaga tudo e grava a, numa transação: ou entra tudo, ou nada.
// Tabela nova com dados do usuário entra aqui também.
func ReplaceAll(d *sql.DB, a All) error {
	return InTx(d, func(tx *sql.Tx) error {
		for _, t := range []string{"check_log", "habit_version", "habit", "event", "setting"} {
			if _, err := tx.Exec("DELETE FROM " + t); err != nil {
				return err
			}
		}
		for k, v := range a.Settings {
			if err := SetSetting(tx, k, v); err != nil {
				return err
			}
		}
		for _, h := range a.Habits {
			if _, err := tx.Exec("INSERT INTO habit(id, name, effort, created_day, ord) VALUES(?, ?, ?, ?, ?)", h.ID, h.Name, h.Effort, h.CreatedDay, h.Order); err != nil {
				return err
			}
			if _, err := SaveHabit(tx, h); err != nil {
				return err
			}
		}
		for _, t := range a.Touches {
			if err := AddCheck(tx, t); err != nil {
				return err
			}
		}
		for _, e := range a.Events {
			if err := AddEvent(tx, e); err != nil {
				return err
			}
		}
		return nil
	})
}
