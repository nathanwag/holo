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
