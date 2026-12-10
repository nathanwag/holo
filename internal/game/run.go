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
	}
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
