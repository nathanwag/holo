package server

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestBackupExportadoRestauraOsHabitosEmOutroBanco(t *testing.T) {
	a := newApp(t, "2026-11-19 08:00")
	var h struct{ ID int }
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, &h)
	a.do("PUT", "/api/settings", map[string]any{"dayStart": "05:30"}, nil)
	a.setNow("2026-11-19 09:00")
	a.do("PUT", "/api/checks", map[string]any{"habitId": h.ID, "day": "2026-11-19", "done": true}, nil)
	a.setNow("2026-11-19 12:00")

	var backup json.RawMessage
	if code := a.do("GET", "/api/backup", nil, &backup); code != 200 {
		t.Fatalf("export = %d", code)
	}
	var want todayResp
	a.do("GET", "/api/today", nil, &want)

	b := newApp(t, "2026-11-19 12:00")
	b.do("POST", "/api/habits", map[string]any{"name": "Some", "schedule": map[string]any{"kind": "daily"}}, nil)
	if code := b.do("PUT", "/api/backup", backup, nil); code != 204 {
		t.Fatalf("import = %d", code)
	}
	var got todayResp
	b.do("GET", "/api/today", nil, &got)
	if len(got.Items) != 1 || !got.Items[0].Done || !reflect.DeepEqual(got, want) {
		t.Fatalf("restaurado %+v, quer %+v", got, want)
	}
	var habits []struct{ Name string }
	b.do("GET", "/api/habits", nil, &habits)
	if len(habits) != 1 || habits[0].Name != "Ler" {
		t.Fatalf("hábitos = %+v", habits)
	}
}

func TestBackupInvalidoNaoApagaNada(t *testing.T) {
	a := newApp(t, "2026-11-19 08:00")
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, nil)
	if code := a.do("PUT", "/api/backup", map[string]any{"app": "outro"}, nil); code != 400 {
		t.Fatalf("got %d", code)
	}
	var habits []struct{ Name string }
	a.do("GET", "/api/habits", nil, &habits)
	if len(habits) != 1 {
		t.Fatal("apagou")
	}
}

func TestBackupSemHabitosExportaListasVaziasNaoNull(t *testing.T) {
	a := newApp(t, "2026-11-19 08:00")
	var raw map[string]json.RawMessage
	if code := a.do("GET", "/api/backup", nil, &raw); code != 200 {
		t.Fatalf("export = %d", code)
	}
	for _, k := range []string{"habits", "checks"} {
		if string(raw[k]) != "[]" {
			t.Errorf("%s = %s, quer []", k, raw[k])
		}
	}
}

func TestBackupComFusoInvalidoNaoEntraEOAppContinuaDePe(t *testing.T) {
	a := newApp(t, "2026-11-19 08:00")
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, nil)
	var backup map[string]any
	a.do("GET", "/api/backup", nil, &backup)
	for _, set := range []map[string]any{{"tz": "Lua/Base"}, {"dayStart": "25:99"}, {"remindAt": "7h"}} {
		backup["settings"] = set
		if code := a.do("PUT", "/api/backup", backup, nil); code != 400 {
			t.Fatalf("%v: import = %d", set, code)
		}
		if code := a.do("GET", "/api/today", nil, nil); code != 200 {
			t.Fatalf("%v: today = %d", set, code)
		}
	}
}
