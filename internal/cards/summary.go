package cards

import "habit-idle/internal/core"

type SetProgress struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Have  int    `json:"have"` // cartas diferentes
	Total int    `json:"total"`
}

type Summary struct {
	Owned    map[string]int `json:"owned"` // id → cópias
	Dex      int            `json:"dex"`   // Pokémon diferentes em alguma carta
	Species  map[int]bool   `json:"-"`     // os números desses Pokémon
	DexTotal int            `json:"dexTotal"`
	Streak   int            `json:"streak"` // dias completos seguidos
	Sets     []SetProgress  `json:"sets"`
	Recent   []string       `json:"recent"` // cartas que tem, da ganha mais recente para a mais antiga
}

// Summarize soma as viradas na coleção atual.
func Summarize(pulls []Pull, cat *Catalog) Summary {
	s := Summary{Owned: map[string]int{}, DexTotal: DexTotal, Sets: []SetProgress{}, Recent: []string{}}
	var lastDay core.Day // o pacote do dia tem várias cartas: a sequência conta o dia uma vez
	for _, p := range pulls {
		if p.Card != "" {
			s.Owned[p.Card] += p.Delta
			if s.Owned[p.Card] <= 0 {
				delete(s.Owned, p.Card)
			}
		}
		if p.Kind == DayPack {
			if p.Delta > 0 {
				if p.Day != lastDay {
					s.Streak++
				}
				lastDay = p.Day
			} else {
				s.Streak = 0
			}
		}
	}
	seen := map[string]bool{}
	for i := len(pulls) - 1; i >= 0; i-- {
		id := pulls[i].Card
		if pulls[i].Delta > 0 && s.Owned[id] > 0 && !seen[id] {
			seen[id] = true
			s.Recent = append(s.Recent, id)
		}
	}
	dex := map[int]bool{}
	have := map[string]int{}
	for id := range s.Owned {
		c, ok := cat.Card(id)
		if !ok {
			continue
		}
		have[c.Set]++
		for _, n := range c.Dex {
			dex[n] = true
		}
	}
	s.Dex = len(dex)
	s.Species = dex
	total := map[string]int{}
	for _, c := range cat.Cards {
		total[c.Set]++
	}
	for _, set := range cat.Sets {
		s.Sets = append(s.Sets, SetProgress{ID: set.ID, Name: set.Name, Have: have[set.ID], Total: total[set.ID]})
	}
	return s
}
