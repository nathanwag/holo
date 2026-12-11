package cards

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"

	"habit-idle/internal/core"
)

type Kind string

const (
	DayPack  Kind = "day"  // dia completo ou incompleto
	WeekPack Kind = "week" // meta semanal batida ou não
	DupPack  Kind = "dup"  // repetidas trocadas por um pacote
)

// Pull: o que a virada fez com a coleção. Delta +1 ganha a carta, negativo
// perde cópias; falha com a coleção vazia fica com Card "" e Delta 0, para a
// sequência.
type Pull struct {
	Day   core.Day `json:"day"`
	Kind  Kind     `json:"kind"`
	Card  string   `json:"card"`
	Delta int      `json:"delta"`
}

type Input struct {
	Habits   []core.Habit
	Checks   []core.Check
	Start    core.Day // primeiro dia da coleção
	From, To core.Day // dias a resolver, inclusive
	Owned    map[string]int
	Catalog  *Catalog
}

type run struct {
	in    Input
	owned map[string]int
	out   []Pull
}

// Resolve decide, dia a dia, o que cada virada de From a To ganha ou perde.
// O sorteio usa semente do dia: resolver de novo dá o mesmo resultado.
func Resolve(in Input) []Pull {
	r := &run{in: in, owned: map[string]int{}}
	for id, n := range in.Owned {
		r.owned[id] = n
	}
	for d := in.From; d <= in.To; d = core.AddDays(d, 1) {
		r.day(d)
		if core.Weekday(d) == 0 {
			r.week(d)
		}
	}
	return r.out
}

func (r *run) day(d core.Day) {
	missions, done := 0, 0
	for _, it := range core.TodayList(r.in.Habits, r.in.Checks, d) {
		if it.Mission() {
			missions++
			if it.Done {
				done++
			}
		}
	}
	switch {
	case missions == 0:
	case done == missions:
		r.gain(d, DayPack, DayWeights)
	default:
		r.lose(d, DayPack)
	}
}

func (r *run) week(sunday core.Day) {
	monday := core.WeekOf(sunday)
	if monday < r.in.Start || len(core.WeekGoals(r.in.Habits, monday)) == 0 {
		return
	}
	misses := core.WeekMisses(r.in.Habits, r.in.Checks, monday)
	if len(misses) == 0 {
		r.gain(sunday, WeekPack, WeekWeights)
		return
	}
	// Uma carta por vez que faltou, somando os hábitos; para quando a coleção acaba.
	n := 0
	for _, m := range misses {
		n += m.Missing
	}
	for range n {
		if !r.lose(sunday, WeekPack) {
			return
		}
	}
}

func (r *run) gain(d core.Day, k Kind, w [nTiers]int) {
	rng := seed(d, string(k), len(r.out))
	tiers := r.in.Catalog.tiers
	total := 0
	for t := range nTiers {
		if len(tiers[t]) > 0 {
			total += w[t]
		}
	}
	roll := rng.IntN(total)
	for t := range nTiers {
		if len(tiers[t]) == 0 {
			continue
		}
		if roll < w[t] {
			card := r.in.Catalog.Cards[tiers[t][rng.IntN(len(tiers[t]))]].ID
			r.add(Pull{Day: d, Kind: k, Card: card, Delta: 1})
			return
		}
		roll -= w[t]
	}
}

// lose tira uma cópia de uma carta sorteada entre as diferentes que o jogador
// tem, todas com a mesma chance. Devolve false quando não havia o que tirar.
func (r *run) lose(d core.Day, k Kind) bool {
	var ids []string
	for id, n := range r.owned {
		if n > 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		if !r.lostAll(d, k) {
			r.add(Pull{Day: d, Kind: k})
		}
		return false
	}
	slices.Sort(ids)
	rng := seed(d, string(k)+"-perda", len(r.out))
	r.add(Pull{Day: d, Kind: k, Card: ids[rng.IntN(len(ids))], Delta: -1})
	return true
}

// lostAll: já tirou carta neste dia e pacote, então a coleção acabou agora e
// não precisa do aviso de coleção vazia.
func (r *run) lostAll(d core.Day, k Kind) bool {
	for _, p := range r.out {
		if p.Day == d && p.Kind == k && p.Delta < 0 {
			return true
		}
	}
	return false
}

func (r *run) add(p Pull) {
	r.out = append(r.out, p)
	if p.Card == "" {
		return
	}
	r.owned[p.Card] += p.Delta
	if p.Delta > 0 && r.owned[p.Card] > DupTrade {
		r.add(Pull{Day: p.Day, Kind: DupPack, Card: p.Card, Delta: -DupTrade})
		r.gain(p.Day, DupPack, DayWeights)
	}
}

func seed(parts ...any) *rand.Rand {
	h := fnv.New64a()
	for _, p := range parts {
		switch v := p.(type) {
		case string:
			h.Write([]byte(v))
		case int:
			h.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16)})
		}
		h.Write([]byte{0})
	}
	s := h.Sum64()
	return rand.New(rand.NewPCG(s, s^0x9e3779b97f4a7c15))
}
