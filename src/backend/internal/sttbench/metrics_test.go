package sttbench

import (
	"math"
	"testing"
)

func TestWordErrorRate(t *testing.T) {
	cases := []struct {
		name, reference, heard string
		want                   float64
	}{
		{"identique", "j'ai vendu du riz", "J'ai vendu du riz.", 0},
		{"un mot faux sur quatre", "j'ai vendu du riz", "j'ai vendu du lit", 0.25},
		{"un mot oublié", "j'ai vendu du riz", "j'ai vendu riz", 0.25},
		{"rien entendu", "j'ai vendu du riz", "", 1},
		{"chiffres groupés ou non", "75000 francs", "75 000 francs", 0},
		{"tout est inventé sur un silence", "", "Bonne soirée.", 1},
		{"silence respecté", "", "", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := WordErrorRate(c.reference, c.heard)
			if math.Abs(got-c.want) > 0.001 {
				t.Fatalf("WordErrorRate(%q, %q) = %v, attendu %v", c.reference, c.heard, got, c.want)
			}
		})
	}
}

func TestAmountMatches(t *testing.T) {
	cases := []struct {
		name, heard string
		want        int64
		ok          bool
	}{
		{"en chiffres", "j'ai vendu 3 sacs à 75 000", 75000, true},
		{"en lettres", "j'ai vendu trois sacs à soixante-quinze mille francs", 75000, true},
		{"mauvais montant", "j'ai vendu à 57 000", 75000, false},
		{"aucun montant entendu", "j'ai vendu du riz", 75000, false},
		{"rien à vérifier", "bonjour", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := AmountMatches(c.heard, c.want); got != c.ok {
				t.Fatalf("AmountMatches(%q, %d) = %v, attendu %v", c.heard, c.want, got, c.ok)
			}
		})
	}
}
