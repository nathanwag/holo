package cards

import "testing"

func TestTierDasRaridadesDoTCGdex(t *testing.T) {
	cases := map[string]Tier{
		"Common":                        Common,
		"None":                          Common,
		"Uncommon":                      Uncommon,
		"Rare":                          Rare,
		"Rare Holo":                     Rare,
		"Promo":                         Rare,
		"Double rare":                   Ultra,
		"Illustration rare":             Ultra,
		"Holo Rare VMAX":                Ultra,
		"Special illustration rare":     Special,
		"Hyper rare":                    Special,
		"Secret Rare":                   Special,
		"Raridade que ainda não existe": Rare,
	}
	for name, want := range cases {
		if got, ok := TierOf(name); !ok || got != want {
			t.Errorf("%s = %v, %v; quer %v", name, got, ok, want)
		}
	}
	for _, pocket := range []string{"One Diamond", "Crown", "Two Shiny", "Three Star"} {
		if _, ok := TierOf(pocket); ok {
			t.Errorf("%s é do TCG Pocket e fica de fora", pocket)
		}
	}
}
