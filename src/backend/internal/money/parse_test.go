package money

import (
	"errors"
	"testing"
)

func TestParseUnderstandsSpokenAmounts(t *testing.T) {
	cases := map[string]Amount{
		"75 000":                            75_000,
		"75.000 francs":                     75_000,
		"75000fcfa":                         75_000,
		"75 000":                            75_000,
		"75 mille":                          75_000,
		"75mille":                           75_000,
		"jé acheté pagne 200mille":          200_000,
		"25mille sorti caisse":              25_000,
		"soixante-quinze mille":             75_000,
		"cinquante-sept mille":              57_000,
		"quatre-vingt-dix-sept mille":       97_000,
		"quatre-vingts francs":              80,
		"vingt et un mille":                 21_000,
		"soixante et onze mille":            71_000,
		"cinq cent mille":                   500_000,
		"deux millions cinq cent mille":     2_500_000,
		"mille francs":                      1_000,
		"75 mille 500":                      75_500,
		"75 francs":                         75,
		"non, c'est 57 000":                 57_000,
		"j'ai vendu 3 sacs de riz à 75 000": 75_000,
		"j'ai vendu trois sacs de riz soixante-quinze mille": 75_000,
		"j'ai vendu un sac de riz à 5000":                    5_000,
	}
	for text, want := range cases {
		got, err := Parse(text)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v ; attendu %d", text, got, err, want)
		}
	}
}

func TestParseNeverGuesses(t *testing.T) {
	cases := map[string]error{
		"j'ai vendu 75":                ErrAmbiguous,
		"soixante-quinze":              ErrAmbiguous,
		"j'ai vendu du riz":            ErrNoAmount,
		"j'ai vendu un sac":            ErrNoAmount,
		"":                             ErrNoAmount,
		"75 000 puis 20 000":           ErrSeveralAmounts,
		"3 sacs à 500":                 ErrSeveralAmounts,
		"deux trois mille":             ErrSeveralAmounts,
		"2,5 millions":                 ErrUnsupported,
		"un million et demi":           ErrUnsupported,
		"75k":                          ErrUnsupported,
		"cinq cents pièces":            ErrUnsupported,
		"zéro franc":                   ErrOutOfRange,
		"999999999999999999999 francs": ErrOutOfRange,
		"900 millions":                 ErrOutOfRange,
	}
	for text, want := range cases {
		if got, err := Parse(text); !errors.Is(err, want) {
			t.Errorf("Parse(%q) = %d, %v ; attendu l'erreur %v", text, got, err, want)
		}
	}
}

func TestStringGroupsThousands(t *testing.T) {
	cases := map[Amount]string{0: "0", 75: "75", 75_000: "75 000", 2_500_000: "2 500 000", -4_000: "-4 000"}
	for amount, want := range cases {
		if got := amount.String(); got != want {
			t.Errorf("String(%d) = %q ; attendu %q", int64(amount), got, want)
		}
	}
}

// Un « mille » écrit au pluriel par habitude se lit comme « mille ».
func TestParseReadsAPluralMille(t *testing.T) {
	if got, err := Parse("vingt milles"); err != nil || got != 20000 {
		t.Fatalf("Parse = %d, %v", got, err)
	}
	if got, err := Parse("20 milles"); err != nil || got != 20000 {
		t.Fatalf("Parse = %d, %v", got, err)
	}
}

// « mille milliards » ne doit jamais devenir mille francs : un milliard n'est pas pris en charge.
func TestParseRefusesBillions(t *testing.T) {
	for _, text := range []string{"mille milliards", "deux milliards de francs", "un milliard"} {
		if _, err := Parse(text); !errors.Is(err, ErrUnsupported) {
			t.Errorf("Parse(%q) : erreur %v, attendu ErrUnsupported", text, err)
		}
	}
}
