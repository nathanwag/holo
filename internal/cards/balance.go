package cards

// Números da coleção. Espelham docs/regras.md: mudou aqui, muda lá.

// Pesos de cada faixa (comum, incomum, rara, ultra, especial). Faixa sem
// carta no catálogo sai do sorteio.
var (
	DayWeights  = [nTiers]int{60, 25, 10, 4, 1}
	WeekWeights = [nTiers]int{30, 30, 25, 10, 5}
)

const (
	DayPackSize = 5    // cartas no pacote do dia completo
	DupTrade    = 3    // repetidas (cópias além da primeira) que viram um pacote
	DexTotal    = 1025 // Pokémon na Pokédex nacional
)
