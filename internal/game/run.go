package game

import (
	"time"

	"habit-idle/internal/core"
)

// Record: tudo o que o jogador fez. O resto do jogo é recalculado dele.
type Record struct {
	Cal     core.Calendar
	Habits  []core.Habit
	Touches []Touch // em ordem de acontecimento
	Events  []Event

	LastSeen time.Time // última visita (zero: nunca)
}

// Snapshot: o dia, o fôlego e o jogo no instante pedido.
type Snapshot struct {
	Now    time.Time
	Day    core.Day
	Items  []core.TodayItem
	Folego FolegoResult
	Game   *State

	Missions, Done int
	Bonus          bool // missões suficientes para o bônus e o baú do dia completo
	Exploring      bool // jogo começado e com fôlego

	Away Away // o que aconteceu desde a última visita
}

// Away: o resumo do Retorno.
type Away struct {
	Show       bool       `json:"show"` // fora há mais de AwayMin e algo aconteceu
	Floors     int        `json:"floors"`
	Coins      int        `json:"coins"`
	Items      []int      `json:"items"` // ids dos itens que caíram dos baús
	Levels     []LogEntry `json:"levels"`
	Bosses     []LogEntry `json:"bosses"`
	Deaths     int        `json:"deaths"`
	DeathFloor int        `json:"deathFloor"` // andar da última queda
}

// Run recalcula fôlego e torre a partir do registro.
func Run(r Record, now time.Time) Snapshot {
	var start *time.Time
	for _, e := range r.Events {
		if _, ok := startHero(e); ok {
			t := e.At
			start = &t
			break
		}
	}
	f := Folego(FolegoInput{Cal: r.Cal, Habits: r.Habits, Touches: r.Touches, Start: start, Now: now})
	st := Play(PlayInput{Cal: r.Cal, Events: r.Events, Segments: f.Segments, Fatigue: f.Fatigue, Complete: f.Complete, Now: now})
	day := r.Cal.DayOf(now)
	items := core.TodayList(r.Habits, core.Checks(r.Touches), day)
	missions, done := countMissions(items)
	return Snapshot{
		Now: now, Day: day, Items: items, Folego: f, Game: st,
		Missions: missions, Done: done, Bonus: missions >= BonusMissions,
		Exploring: st.Started && f.Balance > 0,
		Away:      away(st, r.LastSeen, now),
	}
}

func away(st *State, seen, now time.Time) Away {
	a := Away{Items: []int{}, Levels: []LogEntry{}, Bosses: []LogEntry{}}
	if seen.IsZero() {
		return a
	}
	n := 0
	for _, e := range st.Log {
		if !e.At.After(seen) {
			continue
		}
		n++
		a.Coins += e.Coins
		switch e.Kind {
		case "floor":
			a.Floors++
		case "chest":
			a.Items = append(a.Items, e.Item)
		case "level":
			a.Levels = append(a.Levels, e)
		case "boss":
			a.Bosses = append(a.Bosses, e)
		case "death":
			a.Deaths++
			a.DeathFloor = e.Floor
		}
	}
	a.Show = st.Started && now.Sub(seen) > AwayMin && n > 0
	return a
}

func countMissions(items []core.TodayItem) (missions, done int) {
	for _, it := range items {
		if it.Mission() {
			missions++
			if it.Done {
				done++
			}
		}
	}
	return
}
