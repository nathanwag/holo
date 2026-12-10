package server

import "testing"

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
	if st.Owned != 1 || st.Dex != 1 || st.Streak != 1 || len(st.Unseen) != 1 ||
		st.Unseen[0].Delta != 1 || st.Unseen[0].Card == nil || st.Unseen[0].Card.Name != "Pikachu" {
		t.Fatalf("depois do dia completo: %+v", st)
	}
	if code := a.do("PUT", "/api/seen", nil, nil); code != 204 {
		t.Fatalf("seen = %d", code)
	}

	a.setNow("2026-12-10 07:00") // dia 9 sem marcar
	a.do("GET", "/api/state", nil, &st)
	if st.Owned != 0 || st.Streak != 0 || len(st.Unseen) != 1 || st.Unseen[0].Delta != -1 || st.Unseen[0].Day != "2026-12-09" {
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
	if st.Owned != 1 || st.Streak != 1 || len(st.Unseen) != 1 {
		t.Fatalf("restaurado: %+v", st)
	}
}

func TestBackupAntigoDaTorreAindaEntra(t *testing.T) {
	a := newApp(t, "2026-12-08 09:00")
	old := map[string]any{
		"app": "habit-idle", "version": 1, "settings": map[string]string{},
		"habits": []map[string]any{{"id": 1, "name": "Ler", "effort": 120, "createdDay": "2026-11-01", "versions": []map[string]any{{"from": "2026-11-01", "schedule": map[string]any{"kind": "daily"}}}}},
		"checks": []any{}, "events": []map[string]any{{"at": "2026-11-01T10:00:00Z", "kind": "start", "data": map[string]string{"hero": "kael"}}},
	}
	if code := a.do("PUT", "/api/backup", old, nil); code != 204 {
		t.Fatalf("import = %d", code)
	}
}
