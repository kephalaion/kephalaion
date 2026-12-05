package fusion

import (
	"reflect"
	"testing"
)

func TestRRF(t *testing.T) {
	// b steht in beiden Listen und gewinnt; a schlägt c über das Gewicht.
	got := RRF(60, List{Weight: 1, Keys: []string{"a", "b"}}, List{Weight: 0.5, Keys: []string{"c", "b"}})
	if want := []string{"b", "a", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("RRF = %v, erwartet %v", got, want)
	}
	// Gleichstand: bester Rang, dann Schlüssel; Doppelte zählen einmal.
	got = RRF(60, List{Weight: 1, Keys: []string{"x", "x", "y"}}, List{Weight: 1, Keys: []string{"z", "y"}})
	if want := []string{"y", "x", "z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("RRF = %v, erwartet %v", got, want)
	}
	if got := RRF(60, List{Weight: 1, Keys: []string{"q", "p"}}, List{Weight: 1, Keys: []string{"p", "q"}}); !reflect.DeepEqual(got, []string{"p", "q"}) {
		t.Errorf("Gleichstand: %v", got)
	}
	// Gewicht 0 zählt nicht, ohne Listen leer.
	if got := RRF(60, List{Weight: 0, Keys: []string{"a"}}); len(got) != 0 {
		t.Errorf("Gewicht 0: %v", got)
	}
	if got := RRF(60); got == nil || len(got) != 0 {
		t.Errorf("ohne Listen: %#v", got)
	}
}
