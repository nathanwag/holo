package cards

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"io"
	"sync"
)

// catalog.json.gz: gerado por "habit-idle catalog" a partir do TCGdex. Trocar
// o arquivo não mexe nas cartas já ganhas (elas ficam gravadas pelo id), mas
// muda o que os próximos pacotes sorteiam.
//
//go:embed catalog.json.gz
var embedded []byte

type file struct {
	Sets  []Set  `json:"sets"`
	Cards []Card `json:"cards"`
}

func Save(w io.Writer, cards []Card, sets []Set) error {
	z := gzip.NewWriter(w)
	if err := json.NewEncoder(z).Encode(file{Sets: sets, Cards: cards}); err != nil {
		return err
	}
	return z.Close()
}

func Load(r io.Reader) (*Catalog, error) {
	z, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	var f file
	if err := json.NewDecoder(z).Decode(&f); err != nil {
		return nil, err
	}
	return NewCatalog(f.Cards, f.Sets), nil
}

// Default: o catálogo embutido no binário.
var Default = sync.OnceValue(func() *Catalog {
	c, err := Load(bytes.NewReader(embedded))
	if err != nil {
		panic("catálogo embutido inválido: " + err.Error())
	}
	return c
})
