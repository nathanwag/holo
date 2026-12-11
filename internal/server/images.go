package server

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"habit-idle/internal/cards"
)

// cardImage serve a imagem da carta. Na primeira vez baixa do TCGdex e guarda
// em Images; depois sai do disco, sem rede.
func (s *srv) cardImage(w http.ResponseWriter, r *http.Request) {
	c, ok := s.Catalog.Card(r.PathValue("id"))
	size := r.PathValue("size")
	if !ok || (size != "low" && size != "high") {
		http.NotFound(w, r)
		return
	}
	// O id vem do catálogo, não do pedido: não tem como sair da pasta.
	path := filepath.Join(s.Images, c.ID+"-"+size+".webp")
	if _, err := os.Stat(path); err != nil {
		if err := s.download(c.Image+"/"+size+".webp", path); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, path)
}

func (s *srv) download(url, path string) error {
	res, err := s.Fetch.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("tcgdex: %s", res.Status)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".baixando-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, res.Body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// pokemonArt serve a arte oficial do Pokémon n (PokeAPI), guardada na primeira vez.
func (s *srv) pokemonArt(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 || n > cards.DexTotal {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(s.Images, "pokemon", strconv.Itoa(n)+".png")
	if _, err := os.Stat(path); err != nil {
		if err := s.download(s.Artwork+"/"+strconv.Itoa(n)+".png", path); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, path)
}
