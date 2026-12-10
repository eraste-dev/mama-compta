package money

import "testing"

func TestQuantity(t *testing.T) {
	cases := map[string]Amount{"3 sacs à 75 000": 3, "trois sacs soixante-quinze mille": 3, "pour 65 000": 0, "75k": 0}
	for text, want := range cases {
		if got, ok := Quantity(text); got != want || ok != (want != 0) {
			t.Errorf("Quantity(%q) = %d, %v ; attendu %d", text, got, ok, want)
		}
	}
}
