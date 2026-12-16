package server

import (
	"database/sql"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"habit-idle/internal/cards"
)

type Deps struct {
	DB  *sql.DB
	Web fs.FS
	Now func() time.Time
	// Catalog: as cartas que os pacotes sorteiam (padrão: o embutido).
	Catalog *cards.Catalog
	Images  string       // pasta das imagens de carta já baixadas
	Fetch   *http.Client // para baixar as imagens do TCGdex e do PokeAPI
	Artwork string       // base da arte oficial dos Pokémon ({n}.png)
}

type srv struct{ Deps }

// Server: as rotas HTTP e o lembrete diário (Remind).
type Server struct {
	*srv
	mux *http.ServeMux
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

func New(d Deps) *Server {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Catalog == nil {
		d.Catalog = cards.Default()
	}
	if d.Images == "" {
		d.Images = filepath.Join(os.TempDir(), "habit-idle-cards")
	}
	if d.Artwork == "" {
		d.Artwork = "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/other/official-artwork"
	}
	if d.Fetch == nil {
		d.Fetch = &http.Client{Timeout: 30 * time.Second}
	}
	s := &srv{d}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
	mux.HandleFunc("GET /api/settings", s.getSettings)
	mux.HandleFunc("PUT /api/settings", s.putSettings)
	mux.HandleFunc("GET /api/today", s.today)
	mux.HandleFunc("GET /api/habits", s.listHabits)
	mux.HandleFunc("POST /api/habits", s.createHabit)
	mux.HandleFunc("PUT /api/habits/order", s.reorder)
	mux.HandleFunc("GET /api/habits/{id}", s.habitDetail)
	mux.HandleFunc("PUT /api/habits/{id}", s.updateHabit)
	mux.HandleFunc("DELETE /api/habits/{id}", s.deleteHabit)
	mux.HandleFunc("PUT /api/checks", s.putCheck)
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("PUT /api/seen", s.seen)
	mux.HandleFunc("GET /api/collection", s.collection)
	mux.HandleFunc("GET /api/cards/{id}/{size}", s.cardImage)
	mux.HandleFunc("GET /api/pokedex", s.pokedex)
	mux.HandleFunc("GET /api/pokemon/{n}", s.pokemonArt)
	mux.HandleFunc("GET /api/push", s.pushKey)
	mux.HandleFunc("POST /api/push", s.subscribe)
	mux.HandleFunc("DELETE /api/push", s.unsubscribe)
	mux.HandleFunc("POST /api/push/test", s.pushTest)
	mux.HandleFunc("GET /api/backup", s.exportBackup)
	mux.HandleFunc("PUT /api/backup", s.importBackup)
	if d.Web != nil {
		files := http.FileServerFS(d.Web)
		// Os arquivos embutidos não têm data nem ETag: sem no-cache o iPhone
		// segue com o CSS/JS de antes do deploy.
		mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			files.ServeHTTP(w, r)
		}))
	}
	return &Server{s, mux}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func badRequest(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
}

func fail(w http.ResponseWriter, err error) {
	log.Print(err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
}
