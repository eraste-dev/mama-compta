// Package messages donne les phrases dites à la commerçante (FR-010, NFR-008) : courtes,
// au vouvoiement, à faire valider par le Lead. Le texte est dans locales/.
package messages

import (
	"mamancompta/internal/entries"
	"mamancompta/internal/money"
	"mamancompta/internal/reporting"
)

// Phrases fixes, qui pourront être pré-enregistrées.
var (
	Noted           = fr.text("noted")
	NotNoted        = fr.text("notNoted")
	Repeat          = fr.text("repeat")
	AskAmount       = fr.text("askAmount")
	HumanReview     = fr.text("humanReview")
	ReviewFailed    = fr.text("reviewFailed")
	AskConsent      = fr.text("askConsent") // changer ce texte : changer consentTextVersion
	ConsentGiven    = fr.text("consentGiven")
	Greeting        = fr.text("greeting")
	NothingToCancel = fr.text("nothingToCancel")
	CancelDone      = fr.text("cancelDone")
	AskErase        = fr.text("askErase")
	Erased          = fr.text("erased")
	DataKept        = fr.text("dataKept")
)

var periodKeys = map[reporting.Period]string{
	reporting.Day: "period.day", reporting.Week: "period.week", reporting.Month: "period.month",
}

var kindKeys = map[entries.Kind]string{
	entries.Sale: "kind.sale", entries.Purchase: "kind.purchase",
	entries.BusinessExpense: "kind.businessExpense", entries.PersonalExpense: "kind.personalExpense",
	entries.Savings: "kind.savings",
}

// ReadBack relit la nature et le montant, puis demande confirmation (FR-006).
// La nature est dite pour qu'un achat pris pour une vente soit refusé.
func ReadBack(kind entries.Kind, amount money.Amount) string {
	return fr.text("readBack", "kind", fr.text(kindKeys[kind]), "amount", amount.String())
}

// ConfirmCancel demande confirmation avant d'annuler une écriture (FR-008).
func ConfirmCancel(kind entries.Kind, amount money.Amount) string {
	return fr.text("confirmCancel", "kind", fr.text(kindKeys[kind]), "amount", amount.String())
}

// ClarifyAmount demande l'échelle d'un montant ambigu (FR-005).
func ClarifyAmount(heard money.Amount) string {
	return fr.text("clarifyAmount", "amount", heard.String())
}

// Result formule prudemment le résultat d'une période (FR-011, NFR-015).
func Result(s reporting.Summary) string {
	when := fr.text(periodKeys[s.Period])
	switch {
	case !s.HasData:
		return fr.text("result.none", "when", when)
	case s.Net < 0:
		return fr.text("result.loss", "when", when, "amount", (-s.Net).String())
	}
	return fr.text("result.gain", "when", when, "amount", s.Net.String())
}
