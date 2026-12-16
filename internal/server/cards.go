package server

import (
	"cmp"
	"database/sql"
	"math"
	"net/http"
	"slices"
	"strings"

	"habit-idle/internal/cards"
	"habit-idle/internal/core"
	"habit-idle/internal/db"
)

// resolve grava as viradas que faltam, do dia seguinte ao último resolvido
// até ontem, numa transação (duas abas abertas não resolvem o mesmo dia).
// Sem coleção ainda, ela começa hoje: os dias antigos não dão carta.
func (s *srv) resolve() error {
	return db.InTx(s.DB, func(tx *sql.Tx) error {
		got, err := db.Settings(tx)
		if err != nil {
			return err
		}
		set := withDefaults(got)
		cal, err := calendarOf(set)
		if err != nil {
			return err
		}
		today := cal.DayOf(s.Now())
		yesterday := core.AddDays(today, -1)
		start, through := set["cardsStart"], set["resolvedThrough"]
		if start == "" {
			start, through = today, yesterday
			if err := db.SetSetting(tx, "cardsStart", start); err != nil {
				return err
			}
			return db.SetSetting(tx, "resolvedThrough", through)
		}
		from := core.AddDays(through, 1)
		if from > yesterday {
			return nil
		}
		habits, err := db.Habits(tx)
		if err != nil {
			return err
		}
		log, err := db.CheckLog(tx)
		if err != nil {
			return err
		}
		old, err := db.Pulls(tx)
		if err != nil {
			return err
		}
		in := cards.Input{
			Habits: habits, Checks: core.Checks(log), Start: start, From: from, To: yesterday,
			Owned: cards.Summarize(plain(old), s.Catalog).Owned, Catalog: s.Catalog,
		}
		for _, p := range cards.Resolve(in) {
			if err := db.AddPull(tx, db.Pull{Pull: p}); err != nil {
				return err
			}
		}
		return db.SetSetting(tx, "resolvedThrough", yesterday)
	})
}

func plain(ps []db.Pull) []cards.Pull {
	out := make([]cards.Pull, len(ps))
	for i, p := range ps {
		out[i] = p.Pull
	}
	return out
}

// shownPull: a virada com a carta inteira, para a tela.
type shownPull struct {
	cards.Pull
	Card *cards.Card `json:"card"`
}

func (s *srv) state(w http.ResponseWriter, r *http.Request) {
	if err := s.resolve(); err != nil {
		fail(w, err)
		return
	}
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	day := l.cal.DayOf(s.Now())
	checks := core.Checks(l.Touches)
	items := core.TodayList(l.Habits, checks, day)
	missions, done := 0, 0
	for _, it := range items {
		if it.Mission() {
			missions++
			if it.Done {
				done++
			}
		}
	}
	sum := cards.Summarize(plain(l.Pulls), s.Catalog)
	unseen := []shownPull{}
	for _, p := range l.Pulls {
		if !p.Seen {
			unseen = append(unseen, s.show(p.Pull))
		}
	}
	// A Virada abre as ganhas uma a uma, da mais comum para a mais rara;
	// perdas e trocas vêm depois, na ordem em que aconteceram.
	slices.SortStableFunc(unseen, func(a, b shownPull) int { return cmp.Compare(gainTier(a), gainTier(b)) })
	writeJSON(w, http.StatusOK, map[string]any{
		"day": day, "items": items, "missions": missions, "done": done,
		"streak": sum.Streak, "dex": sum.Dex, "dexTotal": sum.DexTotal,
		"owned": len(sum.Owned), "catalogSize": len(s.Catalog.Cards),
		"unseen": unseen, "recent": s.cardsOf(sum.Recent, 3),
	})
}

// cardsOf: as primeiras n cartas dos ids, inteiras.
func (s *srv) cardsOf(ids []string, n int) []cards.Card {
	out := []cards.Card{}
	for _, id := range ids {
		if len(out) == n {
			break
		}
		if c, ok := s.Catalog.Card(id); ok {
			out = append(out, c)
		}
	}
	return out
}

// gainTier: a raridade da carta ganha; o que não é ganho vai para o fim.
func gainTier(p shownPull) int {
	if p.Delta > 0 && p.Card != nil {
		return int(p.Card.Tier)
	}
	return math.MaxInt
}

func (s *srv) show(p cards.Pull) shownPull {
	out := shownPull{Pull: p}
	if c, ok := s.Catalog.Card(p.Card); ok {
		out.Card = &c
	}
	return out
}

func (s *srv) seen(w http.ResponseWriter, r *http.Request) {
	if err := db.SeeAllPulls(s.DB); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type ownedCard struct {
	cards.Card
	Count int `json:"count"`
}

type slot struct {
	cards.Card
	Number string `json:"number"` // número da carta no set
	Count  int    `json:"count"`
}

// collection: o álbum. Os sets todos (com quantas cartas o jogador tem), as
// cartas dele na ordem do catálogo e as mais recentes. Com ?set=<id>, todas
// as cartas daquele set, com quantas ele tem de cada.
func (s *srv) collection(w http.ResponseWriter, r *http.Request) {
	ps, err := db.Pulls(s.DB)
	if err != nil {
		fail(w, err)
		return
	}
	sum := cards.Summarize(plain(ps), s.Catalog)
	if id := r.URL.Query().Get("set"); id != "" {
		s.setPage(w, id, sum)
		return
	}
	list := []ownedCard{}
	for _, c := range s.Catalog.Cards {
		if n := sum.Owned[c.ID]; n > 0 {
			list = append(list, ownedCard{Card: c, Count: n})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sets": sum.Sets, "cards": list, "dex": sum.Dex, "dexTotal": sum.DexTotal, "recent": s.cardsOf(sum.Recent, 9)})
}

func (s *srv) setPage(w http.ResponseWriter, id string, sum cards.Summary) {
	for _, p := range sum.Sets {
		if p.ID != id {
			continue
		}
		slots := []slot{}
		for _, c := range s.Catalog.SetCards(id) {
			slots = append(slots, slot{Card: c, Number: strings.TrimPrefix(c.ID, id+"-"), Count: sum.Owned[c.ID]})
		}
		writeJSON(w, http.StatusOK, map[string]any{"set": p, "slots": slots})
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "set não existe"})
}

// pokedex: os 1025 Pokémon por geração. O nome só vai para os que o jogador
// tem; os outros a tela mostra em silhueta.
func (s *srv) pokedex(w http.ResponseWriter, r *http.Request) {
	ps, err := db.Pulls(s.DB)
	if err != nil {
		fail(w, err)
		return
	}
	sum := cards.Summarize(plain(ps), s.Catalog)
	type species struct {
		N    int    `json:"n"`
		Name string `json:"name,omitempty"`
		Have bool   `json:"have"`
	}
	type gen struct {
		cards.Gen
		Have int `json:"have"`
	}
	names := cards.PokemonNames()
	list := make([]species, len(names))
	for i, name := range names {
		n := i + 1
		list[i] = species{N: n}
		if sum.Species[n] {
			list[i].Name, list[i].Have = name, true
		}
	}
	gens := make([]gen, len(cards.Gens))
	for i, g := range cards.Gens {
		gens[i].Gen = g
		for n := g.From; n <= g.To; n++ {
			if sum.Species[n] {
				gens[i].Have++
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"have": sum.Dex, "total": len(names), "gens": gens, "species": list})
}
