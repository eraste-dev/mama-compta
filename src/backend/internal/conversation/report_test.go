package conversation

import "testing"

// FR-040, FR-010 : « mon rapport du mois » se dit en peu de phrases, sans rien écrire.
func TestTheMonthlyReportIsSpokenShort(t *testing.T) {
	h := consented(t)
	for _, text := range []string{
		"j'ai vendu pour 75 000 de riz", "oui", "j'ai acheté pour 60 000 de riz", "oui",
	} {
		h.say(text)
	}
	h.expect("mon rapport du mois", "75 000 francs", "15 000 francs", "riz")
}

// FR-040, NFR-015 : sans écriture, aucun chiffre n'est inventé.
func TestTheReportWithoutEntriesSaysNothingIsNoted(t *testing.T) {
	h := consented(t)
	h.expect("mon rapport du mois", "rien noté")
}
