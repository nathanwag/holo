package cards

import (
	"bytes"
	"reflect"
	"testing"
)

func TestCatalogoGravadoVoltaIgual(t *testing.T) {
	cat := oneEach()
	var buf bytes.Buffer
	if err := Save(&buf, cat.Cards, cat.Sets); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Cards, cat.Cards) || !reflect.DeepEqual(got.Sets, cat.Sets) {
		t.Fatalf("got %+v", got)
	}
	if c, ok := got.Card("x"); !ok || c.Tier != Ultra {
		t.Fatalf("busca: %+v %v", c, ok)
	}
}

func TestCartasDoSetEmOrdemDeNumero(t *testing.T) {
	var list []Card
	for _, id := range []string{"s-10", "s-2", "s-TG01", "s-1", "o-3", "s-SV2", "s-TG10", "s-TG2"} {
		list = append(list, Card{ID: id, Set: id[:1]})
	}
	cat := NewCatalog(list, nil)
	var got []string
	for _, c := range cat.SetCards("s") {
		got = append(got, c.ID)
	}
	want := []string{"s-1", "s-2", "s-10", "s-SV2", "s-TG01", "s-TG2", "s-TG10"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
