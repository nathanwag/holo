package cards

import (
	_ "embed"
	"encoding/json"
)

// Nomes em inglês dos 1025 Pokémon, na ordem da Pokédex nacional. Fonte:
// pokemon_species_names.csv do PokeAPI (idioma 9); geração nova, refazer.
//
//go:embed pokedex.json
var pokedexJSON []byte

var names []string

func PokemonNames() []string {
	if names == nil {
		if err := json.Unmarshal(pokedexJSON, &names); err != nil {
			panic(err)
		}
	}
	return names
}

type Gen struct {
	Name string `json:"name"`
	From int    `json:"from"`
	To   int    `json:"to"`
}

var Gens = []Gen{
	{"Kanto", 1, 151}, {"Johto", 152, 251}, {"Hoenn", 252, 386}, {"Sinnoh", 387, 493},
	{"Unova", 494, 649}, {"Kalos", 650, 721}, {"Alola", 722, 809}, {"Galar", 810, 905}, {"Paldea", 906, 1025},
}
