package server

import (
	"fmt"
	"slices"
	"testing"

	"habit-idle/internal/cards"
)

type stateResp struct {
	Day    string `json:"day"`
	Streak int    `json:"streak"`
	Dex    int    `json:"dex"`
	Owned  int    `json:"owned"` // cartas diferentes
	Unseen []struct {
		Day   string `json:"day"`
		Kind  string `json:"kind"`
		Delta int    `json:"delta"`
		Card  *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"card"`
	} `json:"unseen"`
}

func TestViradaDoDiaCompletoDaCartaEFalhaTira(t *testing.T) {
	a := newApp(t, "2026-12-08 09:00")
	var h struct{ ID int }
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, &h)
	var st stateResp
	a.do("GET", "/api/state", nil, &st) // a coleção começa hoje
	if st.Owned != 0 || len(st.Unseen) != 0 {
		t.Fatalf("começo: %+v", st)
	}
	a.do("PUT", "/api/checks", map[string]any{"habitId": h.ID, "day": "2026-12-08", "done": true}, nil)

	a.setNow("2026-12-09 07:00")
	a.do("GET", "/api/state", nil, &st)
	// Pacote de 5 Pikachus (o catálogo de teste só tem ele): 4 cópias trocam 3
	// por uma nova no meio, e ficam 3 cópias de uma carta.
	if st.Owned != 1 || st.Dex != 1 || st.Streak != 1 || len(st.Unseen) != 7 ||
		st.Unseen[0].Delta != 1 || st.Unseen[0].Card == nil || st.Unseen[0].Card.Name != "Pikachu" {
		t.Fatalf("depois do dia completo: %+v", st)
	}
	if code := a.do("PUT", "/api/seen", nil, nil); code != 204 {
		t.Fatalf("seen = %d", code)
	}

	a.setNow("2026-12-10 07:00") // dia 9 sem marcar
	a.do("GET", "/api/state", nil, &st)
	if st.Owned != 1 || st.Streak != 0 || len(st.Unseen) != 1 || st.Unseen[0].Delta != -1 || st.Unseen[0].Day != "2026-12-09" {
		t.Fatalf("depois da falha: %+v", st)
	}
}

func TestDiaJaViradoNaoMudaSeMarcarDepois(t *testing.T) {
	a := newApp(t, "2026-12-08 09:00")
	var h struct{ ID int }
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, &h)
	a.do("GET", "/api/state", nil, nil)
	a.setNow("2026-12-09 07:00")
	a.do("GET", "/api/state", nil, nil) // dia 8 virou incompleto
	a.do("PUT", "/api/checks", map[string]any{"habitId": h.ID, "day": "2026-12-08", "done": true}, nil)
	var st stateResp
	a.do("GET", "/api/state", nil, &st)
	if st.Owned != 0 || len(st.Unseen) != 1 || st.Unseen[0].Delta != 0 {
		t.Fatalf("got %+v", st)
	}
}

func TestBackupLevaAColecao(t *testing.T) {
	a := newApp(t, "2026-12-08 09:00")
	var h struct{ ID int }
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, &h)
	a.do("GET", "/api/state", nil, nil)
	a.do("PUT", "/api/checks", map[string]any{"habitId": h.ID, "day": "2026-12-08", "done": true}, nil)
	a.setNow("2026-12-09 07:00")
	a.do("GET", "/api/state", nil, nil)
	var backup map[string]any
	a.do("GET", "/api/backup", nil, &backup)

	b := newApp(t, "2026-12-09 07:00")
	if code := b.do("PUT", "/api/backup", backup, nil); code != 204 {
		t.Fatalf("import = %d", code)
	}
	var st stateResp
	b.do("GET", "/api/state", nil, &st)
	if st.Owned != 1 || st.Streak != 1 || len(st.Unseen) != 7 {
		t.Fatalf("restaurado: %+v", st)
	}
}

// A importação da versão 1 (jogo da torre) saiu em 11/12/2026: não há backup dela.
func TestBackupAntigoDaTorreNaoEntraMais(t *testing.T) {
	a := newApp(t, "2026-12-08 09:00")
	old := map[string]any{
		"app": "habit-idle", "version": 1, "settings": map[string]string{},
		"habits": []map[string]any{{"id": 1, "name": "Ler", "effort": 120, "createdDay": "2026-11-01", "versions": []map[string]any{{"from": "2026-11-01", "schedule": map[string]any{"kind": "daily"}}}}},
		"checks": []any{}, "events": []map[string]any{{"at": "2026-11-01T10:00:00Z", "kind": "start", "data": map[string]string{"hero": "kael"}}},
	}
	if code := a.do("PUT", "/api/backup", old, nil); code != 400 {
		t.Fatalf("import = %d, quer 400", code)
	}
}

type collectionResp struct {
	Sets []struct {
		ID    string `json:"id"`
		Have  int    `json:"have"`
		Total int    `json:"total"`
	} `json:"sets"`
	Cards []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Count int    `json:"count"`
	} `json:"cards"`
}

// ganharUmPikachu: um dia completo; o pacote de 5 deixa 3 cópias do Pikachu.
func ganharUmPikachu(t *testing.T) *app {
	a := newApp(t, "2026-12-08 09:00")
	var h struct{ ID int }
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, &h)
	a.do("GET", "/api/state", nil, nil)
	a.do("PUT", "/api/checks", map[string]any{"habitId": h.ID, "day": "2026-12-08", "done": true}, nil)
	a.setNow("2026-12-09 07:00")
	a.do("GET", "/api/state", nil, nil)
	return a
}

func TestAlbumMostraSetsECartasDaColecao(t *testing.T) {
	a := ganharUmPikachu(t)
	var c collectionResp
	if code := a.do("GET", "/api/collection", nil, &c); code != 200 {
		t.Fatalf("collection = %d", code)
	}
	if len(c.Sets) != 1 || c.Sets[0].Have != 1 || c.Sets[0].Total != 1 {
		t.Fatalf("sets = %+v", c.Sets)
	}
	if len(c.Cards) != 1 || c.Cards[0].Name != "Pikachu" || c.Cards[0].Count != 3 {
		t.Fatalf("cartas = %+v", c.Cards)
	}
}

// Recomeçar a coleção saiu do app (11/12/2026): nada apaga as cartas por engano.
func TestNaoHaComoRecomecarAColecao(t *testing.T) {
	a := ganharUmPikachu(t)
	if code := a.do("DELETE", "/api/game", nil, nil); code == 204 {
		t.Fatalf("delete = %d, não deveria existir", code)
	}
	var st stateResp
	a.do("GET", "/api/state", nil, &st)
	if st.Owned != 1 {
		t.Fatalf("estado %+v, quer o Pikachu ainda lá", st)
	}
}

func TestEstadoEAlbumTrazemAsCartasRecentes(t *testing.T) {
	a := ganharUmPikachu(t)
	var st struct {
		Recent []struct{ Name string } `json:"recent"`
	}
	a.do("GET", "/api/state", nil, &st)
	if len(st.Recent) != 1 || st.Recent[0].Name != "Pikachu" {
		t.Fatalf("state recent = %+v", st.Recent)
	}
	var c struct {
		Recent []struct{ Name string } `json:"recent"`
	}
	a.do("GET", "/api/collection", nil, &c)
	if len(c.Recent) != 1 || c.Recent[0].Name != "Pikachu" {
		t.Fatalf("collection recent = %+v", c.Recent)
	}
}

func TestSetMostraTodasAsCartasDeleComQuantasTem(t *testing.T) {
	a := ganharUmPikachu(t)
	var s struct {
		Set   struct{ Name string } `json:"set"`
		Slots []struct {
			ID     string `json:"id"`
			Number string `json:"number"`
			Count  int    `json:"count"`
		} `json:"slots"`
	}
	if code := a.do("GET", "/api/collection?set=base1", nil, &s); code != 200 {
		t.Fatalf("set = %d", code)
	}
	if s.Set.Name != "Base Set" || len(s.Slots) != 1 || s.Slots[0].Number != "58" || s.Slots[0].Count != 3 {
		t.Fatalf("set = %+v", s)
	}
	if code := a.do("GET", "/api/collection?set=nao-existe", nil, nil); code != 404 {
		t.Fatalf("set desconhecido = %d", code)
	}
}

func TestPokedexMostraOsQueTemComNomeEOsOutrosEmSilhueta(t *testing.T) {
	a := ganharUmPikachu(t)
	var p struct {
		Have  int `json:"have"`
		Total int `json:"total"`
		Gens  []struct {
			Name     string `json:"name"`
			From, To int
			Have     int `json:"have"`
		} `json:"gens"`
		Species []struct {
			N    int    `json:"n"`
			Name string `json:"name"`
			Have bool   `json:"have"`
		} `json:"species"`
	}
	if code := a.do("GET", "/api/pokedex", nil, &p); code != 200 {
		t.Fatalf("status %d", code)
	}
	if p.Have != 1 || p.Total != 1025 || len(p.Species) != 1025 || len(p.Gens) != 9 || p.Gens[0].Name != "Kanto" || p.Gens[0].Have != 1 {
		t.Fatalf("pokedex = have %d total %d species %d gens %+v", p.Have, p.Total, len(p.Species), p.Gens)
	}
	if s := p.Species[24]; s.N != 25 || !s.Have || s.Name != "Pikachu" {
		t.Fatalf("pikachu = %+v", s)
	}
	if s := p.Species[0]; s.N != 1 || s.Have || s.Name != "" {
		t.Fatalf("bulbasaur ainda não é dele: %+v", s)
	}
}

func TestViradaMostraAsCartasGanhasDaMaisComumParaAMaisRara(t *testing.T) {
	var catalog []cards.Card
	for tier := cards.Common; tier <= cards.Special; tier++ {
		n := 25 + int(tier)
		catalog = append(catalog, cards.Card{ID: fmt.Sprintf("base1-%d", n), Name: fmt.Sprintf("Carta %d", tier), Set: "base1", Tier: tier, Dex: []int{n}})
	}
	a := newAppWith(t, "2026-12-01 09:00", catalog)
	var h struct{ ID int }
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, &h)
	a.do("GET", "/api/state", nil, nil)
	for d := 1; d <= 6; d++ {
		a.setNow(fmt.Sprintf("2026-12-%02d 09:00", d))
		a.do("PUT", "/api/checks", map[string]any{"habitId": h.ID, "day": fmt.Sprintf("2026-12-%02d", d), "done": true}, nil)
	}
	a.setNow("2026-12-07 07:00")
	var st struct {
		Unseen []struct {
			Delta int
			Card  *struct{ Tier int }
		}
	}
	a.do("GET", "/api/state", nil, &st)
	var tiers []int
	for _, p := range st.Unseen {
		if p.Delta > 0 && p.Card != nil {
			tiers = append(tiers, p.Card.Tier)
		}
	}
	if len(tiers) < 30 || !slices.IsSorted(tiers) || tiers[0] == tiers[len(tiers)-1] {
		t.Fatalf("raridades na ordem da virada: %v", tiers)
	}
}
