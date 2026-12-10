package server

import (
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"habit-idle/internal/core"
	"habit-idle/internal/db"
	"habit-idle/internal/game"
)

var eventKinds = []string{"start", "recruit", "squad", "challenge", "buy", "equip", "unequip", "sell", "refine"}

func (s *srv) state(w http.ResponseWriter, r *http.Request) {
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	seen, _ := time.Parse(time.RFC3339, l.set["lastSeen"]) // sem visita: zero
	snap := game.Run(game.Record{Cal: l.cal, Habits: l.Habits, Touches: l.Touches, Events: l.Events, LastSeen: seen}, s.Now())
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
		"rules":    game.Rules,
		"lastSeen": l.set["lastSeen"],
		"away":     snap.Away,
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
	if err := db.AddEvent(s.DB, core.Event{At: s.Now(), Kind: b.Kind, Data: b.Data}); err != nil {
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
