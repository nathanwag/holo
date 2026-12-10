package tcgdex

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"habit-idle/internal/cards"
)

func fake(t *testing.T) *httptest.Server {
	byRarity := map[string]string{
		"Common": `[{"id":"base1-58","name":"Pikachu","rarity":"Common","dexId":[25],"image":"https://a/en/base/base1/58","set":{"id":"base1"}},
		            {"id":"base1-99","name":"Sem imagem","rarity":"Common","dexId":[1],"set":{"id":"base1"}}]`,
		"Hyper rare":  `[{"id":"sv01-250","name":"Miraidon ex","rarity":"Hyper rare","dexId":[1008],"image":"https://a/en/sv/sv01/250","set":{"id":"sv01"}}]`,
		"One Diamond": `[{"id":"A1-001","name":"Bulbasaur","rarity":"One Diamond","dexId":[1],"image":"https://a/en/tcgp/A1/001","set":{"id":"A1"}}]`,
	}
	routes := map[string]string{
		"/en/sets":     `[{"id":"base1","name":"Base Set"},{"id":"vazio","name":"Sem cartas"},{"id":"sv01","name":"Scarlet & Violet"},{"id":"A1","name":"Genetic Apex"}]`,
		"/en/rarities": `["Common","Hyper rare","One Diamond"]`,
		"/pt/cards":    `[{"id":"sv01-250","name":"Miraidon ex","image":"https://a/pt/sv/sv01/250"},{"id":"base1-58","name":"Pikachu sem imagem pt"}]`,
		"/pt/sets":     `[{"id":"sv01","name":"Escarlate e Violeta"}]`,
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/graphql" {
			b, _ := io.ReadAll(r.Body)
			var q struct{ Query string }
			json.Unmarshal(b, &q)
			for rarity, list := range byRarity {
				if strings.Contains(q.Query, `rarity:"`+rarity+`"`) {
					w.Write([]byte(`{"data":{"cards":` + list + `}}`))
					return
				}
			}
			t.Errorf("consulta inesperada: %s", q.Query)
			return
		}
		body, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(body))
	}))
}

func TestCatalogoJuntaRaridadesPortuguesESoCartasComImagem(t *testing.T) {
	srv := fake(t)
	defer srv.Close()
	got, sets, err := Build(srv.Client(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	want := []cards.Card{
		{ID: "base1-58", Name: "Pikachu", Set: "base1", Tier: cards.Common, Dex: []int{25}, Image: "https://a/en/base/base1/58"},
		{ID: "sv01-250", Name: "Miraidon ex", Set: "sv01", Tier: cards.Special, Dex: []int{1008}, Image: "https://a/pt/sv/sv01/250"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("cartas = %+v", got)
	}
	wantSets := []cards.Set{{ID: "base1", Name: "Base Set"}, {ID: "sv01", Name: "Escarlate e Violeta"}}
	if !reflect.DeepEqual(sets, wantSets) {
		t.Errorf("sets = %+v", sets)
	}
}

// O filtro do GraphQL casa por trecho: "Common" também traz "Uncommon".
func TestFiltroDeRaridadeAproximadoNaoDuplicaCarta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/en/sets":
			w.Write([]byte(`[{"id":"base1","name":"Base Set"}]`))
		case "/en/rarities":
			w.Write([]byte(`["Common","Uncommon"]`))
		case "/pt/cards", "/pt/sets":
			w.Write([]byte(`[]`))
		case "/graphql":
			b, _ := io.ReadAll(r.Body)
			list := `[{"id":"base1-30","name":"Ivysaur","rarity":"Uncommon","image":"https://a/30","set":{"id":"base1"}}]`
			if strings.Contains(string(b), `\"Common\"`) {
				list = `[{"id":"base1-44","name":"Bulbasaur","rarity":"Common","image":"https://a/44","set":{"id":"base1"}},` + list[1:]
			}
			w.Write([]byte(`{"data":{"cards":` + list + `}}`))
		}
	}))
	defer srv.Close()
	got, _, err := Build(srv.Client(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Tier != cards.Uncommon || got[1].Tier != cards.Common {
		t.Fatalf("cartas = %+v", got)
	}
}
