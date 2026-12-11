package messages

import (
	"testing"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

func TestSettlementMessages(t *testing.T) {
	cases := []struct{ got, want string }{
		{ReadBackSettlement(SettlementReading{Kind: entries.Sale, Amount: 45_000, Who: "Mariam"}),
			"Mariam vous a payé 45 000 francs. C'est bien ça ?"},
		{ReadBackSettlement(SettlementReading{Kind: entries.Sale, Amount: 500}), "On vous a payé 500 francs"},
		{ReadBackSettlement(SettlementReading{Kind: entries.Purchase, Amount: 40_000, Who: "votre fournisseur"}),
			"Vous avez payé 40 000 francs à votre fournisseur"},
		{ReadBackSettlement(SettlementReading{Kind: entries.Purchase, Amount: 500}), "sur un achat à crédit"},
		{SettlementOver(entries.Sale, 5_000, "Mariam"),
			"Il ne reste que 5 000 francs à encaisser pour Mariam. Est-ce bien 5 000 francs ?"},
		{SettlementOver(entries.Purchase, 5_000, ""), "Il ne reste que 5 000 francs à payer."},
		{SettlementLeft(entries.Sale, 30_000, "Mariam"), "Il reste 30 000 francs à encaisser pour Mariam."},
		{NoCredit(0), "aucun crédit noté pour ce nom."},
		{NoCredit(10_000), "vente de 10 000 francs payée comptant ?"},
		{AskWho(entries.Sale), "Qui vous a payé ?"},
		{AskWho(entries.Purchase), "Qui avez-vous payé ?"},
		{AskWhich([]money.Amount{45_000, 12_000}), "45 000 ou 12 000 ?"},
	}
	for _, c := range cases {
		mustContain(t, c.got, c.want)
	}
}
