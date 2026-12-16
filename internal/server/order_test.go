package server

import (
	"slices"
	"testing"
)

func TestReordenarHabitosMudaAOrdemNaListaENoHoje(t *testing.T) {
	a := newApp(t, "2026-12-16 09:00")
	ids := map[string]int{}
	for _, n := range []string{"Ler", "Correr", "Meditar"} {
		var h struct{ ID int }
		a.do("POST", "/api/habits", map[string]any{"name": n, "schedule": map[string]any{"kind": "daily"}}, &h)
		ids[n] = h.ID
	}
	order := []int{ids["Meditar"], ids["Ler"], ids["Correr"]}
	if code := a.do("PUT", "/api/habits/order", map[string]any{"ids": order}, nil); code != 204 {
		t.Fatalf("PUT order = %d", code)
	}
	var list []struct{ Name string }
	a.do("GET", "/api/habits", nil, &list)
	var today todayResp
	a.do("GET", "/api/today", nil, &today)
	var got, gotToday []string
	for _, h := range list {
		got = append(got, h.Name)
	}
	for _, i := range today.Items {
		gotToday = append(gotToday, i.Habit.Name)
	}
	want := []string{"Meditar", "Ler", "Correr"}
	if !slices.Equal(got, want) || !slices.Equal(gotToday, want) {
		t.Fatalf("hábitos = %v, hoje = %v, quer %v", got, gotToday, want)
	}

	var h struct{ ID int }
	a.do("POST", "/api/habits", map[string]any{"name": "Novo", "schedule": map[string]any{"kind": "daily"}}, &h)
	a.do("GET", "/api/habits", nil, &list)
	if list[len(list)-1].Name != "Novo" {
		t.Fatalf("hábito novo não foi para o fim: %v", list)
	}
	if code := a.do("PUT", "/api/habits/order", map[string]any{"ids": []int{ids["Ler"], 999}}, nil); code != 400 {
		t.Fatalf("id que não existe = %d", code)
	}
}
