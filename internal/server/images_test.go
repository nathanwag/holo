package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"habit-idle/internal/cards"
	"habit-idle/internal/db"
)

func TestImagemDaCartaVemDoTCGdexUmaVezEFicaGuardada(t *testing.T) {
	hits := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/en/base/base1/58/low.webp" {
			http.NotFound(w, r)
			return
		}
		hits++
		w.Write([]byte("webp!"))
	}))
	d, _ := db.Open(":memory:")
	defer d.Close()
	card := cards.Card{ID: "base1-58", Set: "base1", Image: up.URL + "/en/base/base1/58"}
	h := New(Deps{DB: d, Catalog: cards.NewCatalog([]cards.Card{card}, nil), Images: t.TempDir(), Fetch: up.Client()})

	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	for range 2 {
		rec := get("/api/cards/base1-58/low")
		if rec.Code != 200 || rec.Body.String() != "webp!" || rec.Header().Get("Content-Type") != "image/webp" {
			t.Fatalf("got %d %q %q", rec.Code, rec.Body.String(), rec.Header().Get("Content-Type"))
		}
	}
	if hits != 1 {
		t.Fatalf("baixou %d vezes", hits)
	}
	up.Close()
	if rec := get("/api/cards/base1-58/low"); rec.Code != 200 {
		t.Fatalf("sem rede, do cache: %d", rec.Code)
	}
	for _, p := range []string{"/api/cards/nao-existe/low", "/api/cards/base1-58/gigante", "/api/cards/base1-58/high"} {
		if rec := get(p); rec.Code == 200 {
			t.Errorf("%s = 200", p)
		}
	}
}

func TestArteDoPokemonVemDaPokeAPIUmaVez(t *testing.T) {
	hits := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/25.png" {
			http.NotFound(w, r)
			return
		}
		hits++
		w.Write([]byte("png!"))
	}))
	defer up.Close()
	d, _ := db.Open(":memory:")
	defer d.Close()
	h := New(Deps{DB: d, Catalog: cards.NewCatalog(nil, nil), Images: t.TempDir(), Fetch: up.Client(), Artwork: up.URL})
	for range 2 {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/pokemon/25", nil))
		if rec.Code != 200 || rec.Body.String() != "png!" || rec.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("got %d %q", rec.Code, rec.Body.String())
		}
	}
	if hits != 1 {
		t.Fatalf("baixou %d vezes", hits)
	}
	for _, p := range []string{"/api/pokemon/0", "/api/pokemon/1026", "/api/pokemon/abc", "/api/pokemon/..%2f1"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code == 200 {
			t.Errorf("%s = 200", p)
		}
	}
}
