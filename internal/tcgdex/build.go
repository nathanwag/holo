// Package tcgdex monta o catálogo de cartas a partir da API do TCGdex
// (https://tcgdex.dev). Roda uma vez, à mão (habit-idle catalog); o app usa o
// arquivo gerado e não depende da API.
package tcgdex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"habit-idle/internal/cards"
)

const API = "https://api.tcgdex.net/v2"

type apiCard struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Rarity string `json:"rarity"`
	DexID  []int  `json:"dexId"`
	Image  string `json:"image"`
	Set    struct {
		ID string `json:"id"`
	} `json:"set"`
}

// Build lê os sets e as cartas em inglês e usa o português onde a carta tem
// imagem em português. A listagem não traz raridade e a paginação do GraphQL
// não funciona; por isso as cartas vêm do GraphQL filtradas raridade por
// raridade. Ficam de fora as cartas sem imagem e as do TCG Pocket.
func Build(c *http.Client, base string) ([]cards.Card, []cards.Set, error) {
	var sets []cards.Set
	if err := get(c, base+"/en/sets", &sets); err != nil {
		return nil, nil, err
	}
	var rarities []string
	if err := get(c, base+"/en/rarities", &rarities); err != nil {
		return nil, nil, err
	}
	var ptCards []apiCard
	if err := get(c, base+"/pt/cards", &ptCards); err != nil {
		return nil, nil, err
	}
	var ptSets []cards.Set
	if err := get(c, base+"/pt/sets", &ptSets); err != nil {
		return nil, nil, err
	}
	pt := map[string]apiCard{}
	for _, p := range ptCards {
		if p.Image != "" {
			pt[p.ID] = p
		}
	}
	setIndex := map[string]int{}
	for i, s := range sets {
		setIndex[s.ID] = i
	}

	var out []cards.Card
	used := map[string]bool{}
	for _, rarity := range rarities {
		tier, ok := cards.TierOf(rarity)
		if !ok {
			continue
		}
		list, err := byRarity(c, base, rarity)
		if err != nil {
			return nil, nil, fmt.Errorf("raridade %s: %w", rarity, err)
		}
		for _, a := range list {
			// O filtro casa por trecho ("Common" traz "Uncommon").
			if a.Rarity != rarity || a.Image == "" {
				continue
			}
			if _, ok := setIndex[a.Set.ID]; !ok {
				continue
			}
			card := cards.Card{ID: a.ID, Name: a.Name, Set: a.Set.ID, Tier: tier, Dex: a.DexID, Image: a.Image}
			if p, ok := pt[a.ID]; ok {
				card.Name, card.Image = p.Name, p.Image
			}
			out = append(out, card)
			used[a.Set.ID] = true
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := setIndex[out[i].Set], setIndex[out[j].Set]
		if a != b {
			return a < b
		}
		return out[i].ID < out[j].ID
	})

	ptName := map[string]string{}
	for _, s := range ptSets {
		ptName[s.ID] = s.Name
	}
	var keep []cards.Set
	for _, s := range sets {
		if !used[s.ID] {
			continue
		}
		if n := ptName[s.ID]; n != "" {
			s.Name = n
		}
		keep = append(keep, cards.Set{ID: s.ID, Name: s.Name})
	}
	return out, keep, nil
}

func byRarity(c *http.Client, base, rarity string) ([]apiCard, error) {
	q := `{ cards(filters:{rarity:` + strconv.Quote(rarity) + `}) { id name rarity dexId image set { id } } }`
	body, _ := json.Marshal(map[string]string{"query": q})
	res, err := c.Post(base+"/graphql", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var r struct {
		Data struct {
			Cards []apiCard `json:"cards"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return nil, err
	}
	if len(r.Errors) > 0 {
		return nil, fmt.Errorf("graphql: %s", r.Errors[0].Message)
	}
	return r.Data.Cards, nil
}

func get(c *http.Client, url string, out any) error {
	res, err := c.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
