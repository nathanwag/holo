package cards

import (
	"reflect"
	"testing"

	"habit-idle/internal/core"
)

func TestResumoDaColecao(t *testing.T) {
	pulls := []Pull{
		{Day: "2026-12-01", Kind: DayPack, Card: "c", Delta: 1},
		{Day: "2026-12-02", Kind: DayPack, Card: "r", Delta: 1},
		{Day: "2026-12-03", Kind: DayPack, Card: "c", Delta: -1},
		{Day: "2026-12-04", Kind: DayPack, Card: "x", Delta: 1},
		{Day: "2026-12-05", Kind: WeekPack, Card: "r", Delta: 1},
		{Day: "2026-12-06", Kind: DayPack, Card: "z", Delta: 1},
	}
	got := Summarize(pulls, oneEach())
	if !reflect.DeepEqual(got.Owned, map[string]int{"r": 2, "x": 1, "z": 1}) {
		t.Errorf("cartas = %v", got.Owned)
	}
	// r e x são o mesmo Pokémon (3); z não tem Pokémon.
	if got.Dex != 1 || got.DexTotal != 1025 {
		t.Errorf("pokédex = %d/%d", got.Dex, got.DexTotal)
	}
	// A perda do dia 3 zerou; o pacote da semana não conta para a sequência.
	if got.Streak != 2 {
		t.Errorf("sequência = %d", got.Streak)
	}
	want := []SetProgress{{ID: "s1", Name: "Um", Have: 1, Total: 3}, {ID: "s2", Name: "Dois", Have: 2, Total: 2}}
	if !reflect.DeepEqual(got.Sets, want) {
		t.Errorf("sets = %+v", got.Sets)
	}
}

func TestFalhaComColecaoVaziaTambemZeraASequencia(t *testing.T) {
	pulls := []Pull{
		{Day: "2026-12-01", Kind: DayPack, Card: "c", Delta: 1},
		{Day: "2026-12-02", Kind: DayPack, Card: "c", Delta: -1},
		{Day: "2026-12-03", Kind: DayPack},
	}
	if got := Summarize(pulls, oneEach()); got.Streak != 0 || len(got.Owned) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestRecentesSaoAsUltimasCartasGanhasQueAindaTem(t *testing.T) {
	pulls := []Pull{
		{Day: "2026-12-01", Kind: DayPack, Card: "c", Delta: 1},
		{Day: "2026-12-02", Kind: DayPack, Card: "u", Delta: 1},
		{Day: "2026-12-03", Kind: DayPack, Card: "r", Delta: 1},
		{Day: "2026-12-04", Kind: DayPack, Card: "u", Delta: -1},
		{Day: "2026-12-05", Kind: WeekPack, Card: "x", Delta: 1},
		{Day: "2026-12-06", Kind: DayPack, Card: "c", Delta: 1},
	}
	got := Summarize(pulls, oneEach()).Recent
	if want := []string{"c", "x", "r"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("recentes = %v", got)
	}
}

// O pacote do dia tem 5 cartas, mas a sequência conta dias.
func TestSequenciaContaDiasNaoCartas(t *testing.T) {
	var pulls []Pull
	for _, d := range []core.Day{"2026-12-08", "2026-12-09"} {
		for range 5 {
			pulls = append(pulls, Pull{Day: d, Kind: DayPack, Card: "c", Delta: 1})
		}
	}
	if got := Summarize(pulls, oneEach()); got.Streak != 2 {
		t.Fatalf("sequência = %d, quer 2", got.Streak)
	}
}

func TestPokedexTemOs1025NomesEMarcaOsQueOJogadorTem(t *testing.T) {
	names := PokemonNames()
	if len(names) != DexTotal || names[0] != "Bulbasaur" || names[24] != "Pikachu" || names[1024] != "Pecharunt" {
		t.Fatalf("nomes: %d %q %q", len(names), names[0], names[len(names)-1])
	}
	pulls := []Pull{{Day: "2026-12-08", Kind: DayPack, Card: "r", Delta: 1}, {Day: "2026-12-08", Kind: DayPack, Card: "x", Delta: 1}}
	got := Summarize(pulls, oneEach()).Species // r e x são do Pokémon 3
	if len(got) != 1 || !got[3] {
		t.Fatalf("species = %v", got)
	}
}
