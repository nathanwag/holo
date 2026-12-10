package cards

import (
	"sort"
	"strconv"
	"strings"
)

// Tier: faixa de raridade. As raridades do TCGdex têm nomes diferentes em cada
// época; TierOf junta todas em cinco faixas para os pesos do sorteio.
type Tier int

const (
	Common Tier = iota
	Uncommon
	Rare
	Ultra
	Special
	nTiers
)

type Card struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Set   string `json:"set"`
	Tier  Tier   `json:"tier"`
	Dex   []int  `json:"dex,omitempty"`
	Image string `json:"image"` // base do TCGdex, sem "/low.webp"
}

type Set struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Catalog struct {
	Cards []Card
	Sets  []Set
	byID  map[string]int
	tiers [nTiers][]int // índices em Cards, na ordem do catálogo
}

func NewCatalog(cards []Card, sets []Set) *Catalog {
	c := &Catalog{Cards: cards, Sets: sets, byID: map[string]int{}}
	for i, card := range cards {
		c.byID[card.ID] = i
		c.tiers[card.Tier] = append(c.tiers[card.Tier], i)
	}
	return c
}

func (c *Catalog) Card(id string) (Card, bool) {
	i, ok := c.byID[id]
	if !ok {
		return Card{}, false
	}
	return c.Cards[i], true
}

var tierNames = map[string]Tier{
	"Common": Common, "None": Common,
	"Uncommon": Uncommon,
	"Rare":     Rare, "Rare Holo": Rare, "Holo Rare": Rare, "Promo": Rare, "Classic Collection": Rare,
	"Double rare": Ultra, "Ultra Rare": Ultra, "Illustration rare": Ultra, "Holo Rare V": Ultra,
	"Holo Rare VMAX": Ultra, "Holo Rare VSTAR": Ultra, "Rare Holo LV.X": Ultra, "Rare PRIME": Ultra,
	"LEGEND": Ultra, "Amazing Rare": Ultra, "Radiant Rare": Ultra, "Shiny rare": Ultra,
	"Shiny rare V": Ultra, "Shiny rare VMAX": Ultra, "ACE SPEC Rare": Ultra, "Full Art Trainer": Ultra,
	"Pikachu Rare": Ultra, "Black White Rare": Ultra, "Mega Attack Rare": Ultra, "Futuristic Rare": Ultra,
	"Special illustration rare": Special, "Hyper rare": Special, "Secret Rare": Special,
	"Shiny Ultra Rare": Special, "Mega Hyper Rare": Special, "RGB Rare": Special,
}

// Raridades do TCG Pocket (jogo digital): ficam fora da coleção.
var pocketRarities = map[string]bool{
	"One Diamond": true, "Two Diamond": true, "Three Diamond": true, "Four Diamond": true,
	"One Star": true, "Two Star": true, "Three Star": true, "Crown": true,
	"One Shiny": true, "Two Shiny": true,
}

// TierOf: a faixa de uma raridade do TCGdex; raridade nova vira rara. false
// para as do TCG Pocket.
func TierOf(rarity string) (Tier, bool) {
	if pocketRarities[rarity] {
		return 0, false
	}
	if t, ok := tierNames[rarity]; ok {
		return t, true
	}
	return Rare, true
}

// SetCards: as cartas do set na ordem do número impresso nelas: números
// primeiro, depois os prefixados (SV2, TG01…), cada grupo em ordem numérica.
func (c *Catalog) SetCards(set string) []Card {
	var out []Card
	for _, card := range c.Cards {
		if card.Set == set {
			out = append(out, card)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, ni := splitNumber(strings.TrimPrefix(out[i].ID, set+"-"))
		pj, nj := splitNumber(strings.TrimPrefix(out[j].ID, set+"-"))
		if pi != pj {
			return pi < pj
		}
		return ni < nj
	})
	return out
}

// splitNumber separa "TG01" em ("TG", 1); sem número no fim, n é -1.
func splitNumber(s string) (string, int) {
	i := len(s)
	for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
		i--
	}
	n, err := strconv.Atoi(s[i:])
	if err != nil {
		n = -1
	}
	return s[:i], n
}
