package cards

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
