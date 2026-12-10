// Package messages est le catalogue unique des phrases dites à la commerçante
// (FR-010, NFR-008) : courtes, au vouvoiement, à faire valider par le Lead.
package messages

import (
	"fmt"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
	"mamancompta/internal/reporting"
)

// Phrases fixes, qui pourront être pré-enregistrées.
const (
	Noted       = "C'est noté."
	NotNoted    = "D'accord, je n'ai rien noté."
	Repeat      = "Je n'ai pas bien compris, pouvez-vous répéter ?"
	HumanReview = "Une personne va vérifier votre message."
	AskConsent  = "Je note vos ventes et vos achats pour calculer ce que vous gagnez. " +
		"Êtes-vous d'accord ?"
	ConsentGiven    = "Merci. Dites-moi ce que vous avez vendu ou acheté."
	NothingToCancel = "Il n'y a rien à annuler."
	CancelDone      = "C'est annulé."
)

var periodNames = map[reporting.Period]string{
	reporting.Day: "aujourd'hui", reporting.Week: "cette semaine", reporting.Month: "ce mois",
}

// ReadBack relit la nature et le montant, puis demande confirmation (FR-006).
// La nature est dite pour qu'un achat pris pour une vente soit refusé.
func ReadBack(kind entries.Kind, amount money.Amount) string {
	return fmt.Sprintf("%s de %s francs. C'est bien ça ?", kindNames[kind], amount)
}

// ConfirmCancel demande confirmation avant d'annuler une écriture (FR-008).
func ConfirmCancel(kind entries.Kind, amount money.Amount) string {
	return fmt.Sprintf("Voulez-vous annuler : %s de %s francs ?", kindNames[kind], amount)
}

var kindNames = map[entries.Kind]string{
	entries.Sale: "Vente", entries.Purchase: "Achat", entries.BusinessExpense: "Dépense du commerce",
	entries.PersonalExpense: "Dépense personnelle", entries.Savings: "Épargne",
}

// ClarifyAmount demande l'échelle d'un montant ambigu (FR-005).
func ClarifyAmount(heard money.Amount) string {
	return fmt.Sprintf("%s mille ou %s francs ?", heard, heard)
}

// Result formule prudemment le résultat d'une période (FR-011, NFR-015).
func Result(s reporting.Summary) string {
	when := periodNames[s.Period]
	switch {
	case !s.HasData:
		return fmt.Sprintf("Je n'ai rien noté %s.", when)
	case s.Net < 0:
		return fmt.Sprintf("D'après ce que j'ai noté %s, vous avez dépensé environ %s francs de plus "+
			"que vous n'avez vendu.", when, -s.Net)
	}
	return fmt.Sprintf("D'après ce que j'ai noté %s, vous avez gagné environ %s francs.", when, s.Net)
}
