package server

import (
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"habit-idle/internal/db"
	"habit-idle/internal/game"
)

var eventKinds = []string{"start", "recruit", "squad", "challenge", "buy", "equip", "unequip", "sell", "refine"}

// compute recalcula fôlego e jogo a partir do banco.
func (s *srv) compute(set map[string]string) (game.Snapshot, error) {
	cal, err := calendarOf(set)
	if err != nil {
		return game.Snapshot{}, err
	}
	habits, err := db.Habits(s.DB)
	if err != nil {
		return game.Snapshot{}, err
	}
	log, err := db.CheckLog(s.DB)
	if err != nil {
		return game.Snapshot{}, err
	}
	evs, err := db.Events(s.DB)
	if err != nil {
		return game.Snapshot{}, err
	}
	events := make([]game.Event, 0, len(evs))
	for _, e := range evs {
		events = append(events, game.Event{ID: e.ID, At: e.At, Kind: e.Kind, Data: json.RawMessage(e.Data)})
	}
	return game.Run(game.Record{Cal: cal, Habits: habits, Touches: log, Events: events}, s.Now()), nil
}

func (s *srv) state(w http.ResponseWriter, r *http.Request) {
	set, err := s.settings()
	if err != nil {
		fail(w, err)
		return
	}
	snap, err := s.compute(set)
	if err != nil {
		fail(w, err)
		return
	}
	f := snap.Folego
	var until any
	if !f.Until.IsZero() {
		until = f.Until
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"day": snap.Day, "now": snap.Now, "items": snap.Items,
		"missions": snap.Missions, "done": snap.Done, "bonus": snap.Bonus,
		"folego": map[string]any{
			"balance": int(f.Balance.Minutes()), "until": until, "exploring": snap.Exploring, "cap": int(game.FolegoCap.Minutes()),
		},
		"game":     snap.Game,
		"catalog":  game.Catalog,
		"lastSeen": set["lastSeen"],
	})
}

func (s *srv) postEvent(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Kind string          `json:"kind"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		badRequest(w, err.Error())
		return
	}
	if !slices.Contains(eventKinds, b.Kind) {
		badRequest(w, "evento desconhecido")
		return
	}
	if len(b.Data) == 0 {
		b.Data = json.RawMessage("{}")
	}
	if err := db.AddEvent(s.DB, db.Event{At: s.Now(), Kind: b.Kind, Data: string(b.Data)}); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("{}"))
}

func (s *srv) seen(w http.ResponseWriter, r *http.Request) {
	if err := db.SetSetting(s.DB, "lastSeen", s.Now().UTC().Format(time.RFC3339)); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *srv) resetGame(w http.ResponseWriter, r *http.Request) {
	if err := db.ResetGame(s.DB); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
