package conversation

import (
	"testing"

	"mamancompta/internal/entries"
)

// FR-004 : un mot d'achat clair ne doit jamais être lu comme une vente (le gain serait faux).
func TestPurchaseCuesAreNotReadAsSales(t *testing.T) {
	cases := map[string]entries.Kind{
		"jé pri pagne pour vendre 200mille":                           entries.Purchase,
		"j'ai acheté du riz pour le vendre":                           entries.Purchase,
		"ma payé riz quarante mille chez grossiste":                   entries.Purchase,
		"Réapprovisionnement poisson 40 000 FCFA auprès du grossiste": entries.Purchase,
		"j'ai payé 25 000 de poisson au fournisseur":                  entries.Purchase,
		"j'ai vendu du riz au grossiste":                              entries.Sale,
		"j'ai vendu 3 sacs de riz à 75 000":                           entries.Sale,
		"j'ai payé le loyer 25 000":                                   entries.BusinessExpense,
	}
	for text, want := range cases {
		if got := operationKind(normalize(text)); got != want {
			t.Errorf("%q lu %v ; attendu %v", text, got, want)
		}
	}
}

// ADR-007 : le code vérifie ce que le modèle a lu. Une vente lue sans mot de vente, avec un mot d'achat, devient achat.
func TestCheckedKindCorrectsASaleReadWithoutSellingWords(t *testing.T) {
	if got := checkedKind(normalize("ma payé riz 40 000 chez grossiste"), entries.Sale); got != entries.Purchase {
		t.Errorf("lu %v ; attendu Purchase", got)
	}
	if got := checkedKind(normalize("j'ai vendu du riz au grossiste"), entries.Sale); got != entries.Sale {
		t.Errorf("une vraie vente a changé : %v", got)
	}
	if got := checkedKind(normalize("jé payé taxi 2 000"), entries.PersonalExpense); got != entries.PersonalExpense {
		t.Errorf("le code ne corrige que les ventes : %v", got)
	}
}
