package cards

import (
	"reflect"
	"testing"

	"habit-idle/internal/core"
)

var daily = core.Schedule{Kind: core.Daily}

func habit(id int, from core.Day, s core.Schedule) core.Habit {
	return core.Habit{ID: id, Name: "h", CreatedDay: from, Order: id, Versions: []core.Version{{From: from, Schedule: s}}}
}

// Um catálogo com uma carta por faixa deixa o sorteio previsível pela faixa.
func oneEach() *Catalog {
	return NewCatalog([]Card{
		{ID: "c", Name: "Comum", Set: "s1", Tier: Common, Dex: []int{1}},
		{ID: "u", Name: "Incomum", Set: "s1", Tier: Uncommon, Dex: []int{2}},
		{ID: "r", Name: "Rara", Set: "s1", Tier: Rare, Dex: []int{3}},
		{ID: "x", Name: "Ultra", Set: "s2", Tier: Ultra, Dex: []int{3}},
		{ID: "z", Name: "Especial", Set: "s2", Tier: Special},
	}, []Set{{ID: "s1", Name: "Um"}, {ID: "s2", Name: "Dois"}})
}

func TestDiaCompletoDaUmaCarta(t *testing.T) {
	cat := NewCatalog([]Card{{ID: "só", Tier: Common}}, nil)
	in := Input{
		Habits:  []core.Habit{habit(1, "2026-12-01", daily), habit(2, "2026-12-01", daily)},
		Checks:  []core.Check{{HabitID: 1, Day: "2026-12-08"}, {HabitID: 2, Day: "2026-12-08"}},
		Start:   "2026-12-08",
		From:    "2026-12-08",
		To:      "2026-12-08",
		Catalog: cat,
	}
	got := Resolve(in)
	if len(got) != 1 || got[0] != (Pull{Day: "2026-12-08", Kind: DayPack, Card: "só", Delta: 1}) {
		t.Fatalf("got %+v", got)
	}
}

func TestDiaIncompletoPerdeUmaCartaDaColecao(t *testing.T) {
	in := Input{
		Habits:  []core.Habit{habit(1, "2026-12-01", daily), habit(2, "2026-12-01", daily)},
		Checks:  []core.Check{{HabitID: 1, Day: "2026-12-08"}},
		Start:   "2026-12-01",
		From:    "2026-12-08",
		To:      "2026-12-08",
		Owned:   map[string]int{"r": 2},
		Catalog: oneEach(),
	}
	got := Resolve(in)
	if len(got) != 1 || got[0] != (Pull{Day: "2026-12-08", Kind: DayPack, Card: "r", Delta: -1}) {
		t.Fatalf("got %+v", got)
	}
}

func TestDiaIncompletoComColecaoVaziaSoMarcaAFalha(t *testing.T) {
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", daily)}, Start: "2026-12-01",
		From: "2026-12-08", To: "2026-12-08", Catalog: oneEach(),
	}
	got := Resolve(in)
	if len(got) != 1 || got[0] != (Pull{Day: "2026-12-08", Kind: DayPack}) {
		t.Fatalf("got %+v", got)
	}
}

func TestDiaSemHabitoDiarioNaoGanhaNemPerde(t *testing.T) {
	quarta := core.Schedule{Kind: core.Days, Days: []int{3}}
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", quarta), habit(2, "2026-12-01", core.Schedule{Kind: core.Weekly, Times: 2})},
		Start:  "2026-12-01", From: "2026-12-08", To: "2026-12-08", // terça
		Owned: map[string]int{"c": 1}, Catalog: oneEach(),
	}
	if got := Resolve(in); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func weekly(n int) core.Schedule { return core.Schedule{Kind: core.Weekly, Times: n} }

// Semana de 2026-12-07 (segunda) a 2026-12-13 (domingo).
func TestSemanaComMetaBatidaDaUmaCartaNoDomingo(t *testing.T) {
	cat := NewCatalog([]Card{{ID: "só", Tier: Rare}}, nil)
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", weekly(2))},
		Checks: []core.Check{{HabitID: 1, Day: "2026-12-08"}, {HabitID: 1, Day: "2026-12-11"}},
		Start:  "2026-12-07", From: "2026-12-07", To: "2026-12-13", Catalog: cat,
	}
	got := Resolve(in)
	if len(got) != 1 || got[0] != (Pull{Day: "2026-12-13", Kind: WeekPack, Card: "só", Delta: 1}) {
		t.Fatalf("got %+v", got)
	}
}

func TestSemanaComMetaPerdidaPerdeUmaCarta(t *testing.T) {
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", weekly(2)), habit(2, "2026-12-01", weekly(1))},
		Checks: []core.Check{{HabitID: 1, Day: "2026-12-08"}, {HabitID: 1, Day: "2026-12-11"}},
		Start:  "2026-12-07", From: "2026-12-07", To: "2026-12-13",
		Owned: map[string]int{"u": 1}, Catalog: oneEach(),
	}
	got := Resolve(in)
	if len(got) != 1 || got[0] != (Pull{Day: "2026-12-13", Kind: WeekPack, Card: "u", Delta: -1}) {
		t.Fatalf("got %+v", got)
	}
}

// Cada vez que faltou na meta custa uma carta (decidido em 11/12/2026):
// treino 1 de 4 perde 3, alongamento 3 de 4 perde 1.
func TestSemanaPerdeUmaCartaPorVezQueFaltou(t *testing.T) {
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", weekly(4)), habit(2, "2026-12-01", weekly(4))},
		Checks: []core.Check{{HabitID: 1, Day: "2026-12-08"},
			{HabitID: 2, Day: "2026-12-08"}, {HabitID: 2, Day: "2026-12-09"}, {HabitID: 2, Day: "2026-12-10"}},
		Start: "2026-12-07", From: "2026-12-07", To: "2026-12-13",
		Owned: map[string]int{"c": 3, "u": 3}, Catalog: oneEach(),
	}
	got := Resolve(in)
	lost := 0
	for _, p := range got {
		if p.Day != "2026-12-13" || p.Kind != WeekPack || p.Delta != -1 || p.Card == "" {
			t.Fatalf("pull inesperado %+v em %+v", p, got)
		}
		lost++
	}
	if lost != 4 {
		t.Fatalf("perdeu %d, quer 4: %+v", lost, got)
	}
}

// Sem cartas para tirar, a perda para: um aviso só, não um por vez que faltou.
func TestSemanaPerdeAteAColecaoAcabar(t *testing.T) {
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", weekly(4))},
		Start:  "2026-12-07", From: "2026-12-07", To: "2026-12-13",
		Owned: map[string]int{"u": 1}, Catalog: oneEach(),
	}
	got := Resolve(in)
	if len(got) != 1 || got[0] != (Pull{Day: "2026-12-13", Kind: WeekPack, Card: "u", Delta: -1}) {
		t.Fatalf("got %+v", got)
	}
	in.Owned = nil
	if got := Resolve(in); len(got) != 1 || got[0] != (Pull{Day: "2026-12-13", Kind: WeekPack}) {
		t.Fatalf("coleção vazia: got %+v", got)
	}
}

func TestSemanaQueComecouAntesDaColecaoNaoConta(t *testing.T) {
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", weekly(1))},
		Start:  "2026-12-09", From: "2026-12-13", To: "2026-12-13",
		Owned: map[string]int{"u": 1}, Catalog: oneEach(),
	}
	if got := Resolve(in); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestTresRepetidasViramUmPacote(t *testing.T) {
	cat := NewCatalog([]Card{{ID: "só", Tier: Common}}, nil)
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", daily)},
		Checks: []core.Check{{HabitID: 1, Day: "2026-12-08"}},
		Start:  "2026-12-01", From: "2026-12-08", To: "2026-12-08",
		Owned: map[string]int{"só": 3}, Catalog: cat,
	}
	want := []Pull{
		{Day: "2026-12-08", Kind: DayPack, Card: "só", Delta: 1},
		{Day: "2026-12-08", Kind: DupPack, Card: "só", Delta: -3},
		{Day: "2026-12-08", Kind: DupPack, Card: "só", Delta: 1},
	}
	if got := Resolve(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

// Pacotes do dia: comum sai muito. Pacotes da semana: rara ou melhor sai mais.
func TestRaridadeDosPacotes(t *testing.T) {
	share := func(kind Kind, tiers ...string) float64 {
		in := Input{
			Habits: []core.Habit{habit(1, "2020-01-01", daily), habit(2, "2020-01-01", weekly(1))},
			Start:  "2020-01-06", From: "2020-01-06", To: "2025-06-29", Catalog: oneEach(),
		}
		for d := in.From; d <= in.To; d = core.AddDays(d, 1) {
			in.Checks = append(in.Checks, core.Check{HabitID: 1, Day: d}, core.Check{HabitID: 2, Day: d})
		}
		n, hit := 0, 0
		for _, p := range Resolve(in) {
			if p.Kind != kind {
				continue
			}
			n++
			for _, id := range tiers {
				if p.Card == id {
					hit++
				}
			}
		}
		return float64(hit) / float64(n)
	}
	if c := share(DayPack, "c"); c < 0.55 || c > 0.65 {
		t.Errorf("comum no dia = %.2f, quer ~0,60", c)
	}
	if e := share(DayPack, "z"); e > 0.03 {
		t.Errorf("especial no dia = %.3f, quer ~0,01", e)
	}
	if r := share(WeekPack, "r", "x", "z"); r < 0.30 || r > 0.50 {
		t.Errorf("rara ou melhor na semana = %.2f, quer ~0,40", r)
	}
}

func TestFaixaSemCartaSaiDoSorteio(t *testing.T) {
	cat := NewCatalog([]Card{{ID: "ultra", Tier: Ultra}}, nil)
	in := Input{
		Habits: []core.Habit{habit(1, "2026-12-01", daily)},
		Checks: []core.Check{{HabitID: 1, Day: "2026-12-08"}},
		Start:  "2026-12-01", From: "2026-12-08", To: "2026-12-08", Catalog: cat,
	}
	if got := Resolve(in); len(got) != 1 || got[0].Card != "ultra" {
		t.Fatalf("got %+v", got)
	}
}
