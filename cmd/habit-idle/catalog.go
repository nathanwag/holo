package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"habit-idle/internal/cards"
	"habit-idle/internal/tcgdex"
)

// catalog baixa do TCGdex o catálogo de cartas e grava o arquivo que vai
// embutido no binário (internal/cards/catalog.json.gz).
func catalog() error {
	out := "internal/cards/catalog.json.gz"
	if len(os.Args) > 2 {
		out = os.Args[2]
	}
	list, sets, err := tcgdex.Build(&http.Client{Timeout: 5 * time.Minute}, tcgdex.API)
	if err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := cards.Save(f, list, sets); err != nil {
		f.Close()
		return err
	}
	fmt.Printf("catálogo: %d cartas em %d sets → %s\n", len(list), len(sets), out)
	return f.Close()
}
