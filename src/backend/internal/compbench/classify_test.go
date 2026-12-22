package compbench

import "testing"

// Réponses réelles de l'application relevées le 18/12 : le classement doit les reconnaître.
func TestClassifyRecognisesRealReplies(t *testing.T) {
	cases := []struct {
		name, reply, expects, kind string
		amount                     int64
		want                       string
		wantAmount                 int64
	}{
		{"vente", "Vente de 3 000 francs. C'est bien ça ?", "yes_no", "sale", 3000, Sale, 3000},
		{"achat", "Achat de 1 500 francs. C'est bien ça ?", "yes_no", "purchase", 1500, Purchase, 1500},
		{"dépense du commerce", "Dépense du commerce de 700 francs. C'est bien ça ?", "yes_no", "business_expense", 700, BusinessExpense, 700},
		{"dépense personnelle", "Dépense personnelle de 700 francs. C'est bien ça ?", "yes_no", "personal_expense", 700, PersonalExpense, 700},
		{"règlement reçu", "Awa vous a payé 5 000 francs. C'est bien ça ?", "yes_no", "", 0, Settlement, 5000},
		{"règlement payé", "Vous avez payé 2 000 francs à Awa. C'est bien ça ?", "yes_no", "", 0, Settlement, 2000},
		{"règlement sans crédit noté", "Je n'ai aucun crédit noté pour ce nom. Voulez-vous noter une vente de 10 000 francs payée comptant ?", "yes_no", "sale", 10000, Settlement, 10000},
		{"résultat du jour", "Je n'ai rien noté aujourd'hui.", "", "", 0, ResultDay, 0},
		{"résultat de la semaine", "Je n'ai rien noté cette semaine.", "", "", 0, ResultWeek, 0},
		{"résultat du mois", "Je n'ai rien noté ce mois.", "", "", 0, ResultMonth, 0},
		{"résultat avec chiffres", "D'après ce que j'ai noté aujourd'hui, vous avez gagné environ 5 000 francs.", "", "", 0, ResultDay, 0},
		{"bilan", "Ce mois, d'après ce que j'ai noté, vous avez vendu environ 9 000 francs et gagné environ 4 000 francs.", "", "", 0, Balance, 0},
		{"dû", "Personne ne vous doit rien, et vous ne devez rien.", "", "", 0, Owed, 0},
		{"dû avec montant", "Vous avez 5 000 francs à encaisser.", "", "", 0, Owed, 0},
		{"en tout ou chacun", "75 000 francs en tout, ou 75 000 francs chacun ?", "", "", 0, AskEach, 0},
		{"montant manquant", "J'ai compris. Quel est le montant ?", "", "", 0, Unclear, 0},
		{"à qui", "À qui avez-vous vendu à crédit ?", "", "", 0, Unclear, 0},
		{"échelle", "3 mille ou 3 francs ?", "scale", "sale", 3, Unclear, 0},
		{"passé seulement", "Je ne peux noter que ce qui est déjà passé.", "", "", 0, Unclear, 0},
		{"répéter", "Je n'ai pas bien compris, pouvez-vous répéter ?", "", "", 0, Repeat, 0},
		{"revue", "Je n'ai pas bien compris. Une personne va vérifier.", "", "", 0, Review, 0},
		{"salutation", "Bonjour. Comment puis-je vous aider aujourd'hui ?", "", "", 0, Greeting, 0},
		{"inconnu", "Réponse jamais vue", "", "", 0, Other, 0},
	}
	for _, c := range cases {
		got := Classify(c.reply, c.expects, c.kind, c.amount)
		if got.Intent != c.want || got.Amount != c.wantAmount {
			t.Errorf("%s : %q → %s/%d, attendu %s/%d", c.name, c.reply, got.Intent, got.Amount, c.want, c.wantAmount)
		}
	}
}

func TestParseAmountReadsSpacedAndNonBreakingDigits(t *testing.T) {
	for reply, want := range map[string]int64{
		"vous a payé 75 000 francs.": 75000, "payé 5\u00a0000 francs": 5000, "payé 5\u202f000 francs": 5000, "payé 700 francs": 700, "rien": 0,
	} {
		if got := parseAmount(reply); got != want {
			t.Errorf("parseAmount(%q) = %d, attendu %d", reply, got, want)
		}
	}
}
