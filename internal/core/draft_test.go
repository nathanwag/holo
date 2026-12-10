package core

import (
	"reflect"
	"testing"
)

func TestRascunhoLimpoTiraEspacosEOQueNaoEDaFrequencia(t *testing.T) {
	d, err := Draft{Name: "  Ler  ", Effort: 120, Schedule: Schedule{Kind: Daily, Days: []int{1}, Times: 3}}.Clean()
	if err != nil || d.Name != "Ler" || !reflect.DeepEqual(d.Schedule, Schedule{Kind: Daily}) {
		t.Fatalf("got %+v, %v", d, err)
	}
	d, _ = Draft{Name: "Correr", Effort: 180, Schedule: Schedule{Kind: Weekly, Days: []int{2}, Times: 2}}.Clean()
	if !reflect.DeepEqual(d.Schedule, Schedule{Kind: Weekly, Times: 2}) {
		t.Fatalf("semanal: %+v", d.Schedule)
	}
}

func TestRascunhoInvalidoDizOMotivo(t *testing.T) {
	ok := Draft{Name: "Ler", Effort: 60, Schedule: Schedule{Kind: Daily}}
	bad := map[string]func(*Draft){
		"nome vazio":                      func(d *Draft) { d.Name = "   " },
		"esforço deve ser 60, 120 ou 180": func(d *Draft) { d.Effort = 90 },
		"escolha pelo menos um dia":       func(d *Draft) { d.Schedule = Schedule{Kind: Days} },
		"dia da semana inválido":          func(d *Draft) { d.Schedule = Schedule{Kind: Days, Days: []int{7}} },
		"vezes por semana entre 1 e 7":    func(d *Draft) { d.Schedule = Schedule{Kind: Weekly, Times: 8} },
		"frequência inválida":             func(d *Draft) { d.Schedule = Schedule{Kind: "mensal"} },
	}
	for want, change := range bad {
		d := ok
		change(&d)
		if _, err := d.Clean(); err == nil || err.Error() != want {
			t.Errorf("%s: got %v", want, err)
		}
	}
}

func TestRascunhoViraHabitoNovoOuRevisaODeHoje(t *testing.T) {
	d := Draft{Name: "Ler", Effort: 120, Schedule: Schedule{Kind: Daily}}
	h := d.New("2026-11-19")
	if h.Name != "Ler" || h.CreatedDay != "2026-11-19" || len(h.Versions) != 1 || h.Versions[0].From != "2026-11-19" {
		t.Fatalf("novo: %+v", h)
	}
	d.Name, d.Archived = "Ler mais", true
	h = d.Apply(h, "2026-11-21")
	if h.Name != "Ler mais" || len(h.Versions) != 2 || !h.Versions[1].Archived || h.Versions[1].From != "2026-11-21" {
		t.Fatalf("revisado: %+v", h)
	}
}
