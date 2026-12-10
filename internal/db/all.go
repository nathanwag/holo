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
	Pulls    []Pull
}

// ReadAll lê tudo numa transação, para o recálculo ver um momento só.
// As listas vazias vêm como [] (o backup não exporta null).
func ReadAll(d *sql.DB) (All, error) {
	a := All{Habits: []core.Habit{}, Touches: []core.Touch{}, Pulls: []Pull{}}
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
		ps, err := Pulls(tx)
		if err != nil {
			return err
		}
		a.Pulls = append(a.Pulls, ps...)
		a.Habits = append(a.Habits, hs...)
		a.Touches = append(a.Touches, ts...)
		return nil
	})
	return a, err
}

// ReplaceAll apaga tudo e grava a, numa transação: ou entra tudo, ou nada.
// Tabela nova com dados do usuário entra aqui também.
func ReplaceAll(d *sql.DB, a All) error {
	return InTx(d, func(tx *sql.Tx) error {
		for _, t := range []string{"pull", "check_log", "habit_version", "habit", "setting"} {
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
			if _, err := tx.Exec("INSERT INTO habit(id, name, created_day, ord) VALUES(?, ?, ?, ?)", h.ID, h.Name, h.CreatedDay, h.Order); err != nil {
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
		for _, p := range a.Pulls {
			if err := AddPull(tx, p); err != nil {
				return err
			}
		}
		return nil
	})
}
