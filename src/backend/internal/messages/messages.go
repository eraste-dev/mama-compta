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
	Wait            = fr.text("wait")
	AskPayDirection = fr.text("askPayDirection")
	NothingToCancel = fr.text("nothingToCancel")
	CancelDone      = fr.text("cancelDone")
	AskErase        = fr.text("askErase")
	EraseHowTo      = fr.text("eraseHowTo")
	Erased          = fr.text("erased")
	DataKept        = fr.text("dataKept")
	// CreditNotAllowed : un crédit ne se dit que pour une vente ou un achat (FR-034).
	CreditNotAllowed = fr.text("creditNotAllowed")
	// AskShape : « j'ai fait 25 000 » est une vente ou le total d'une journée ? (FR-033)
	AskShape = fr.text("askShape")
	// AskNature : un total de dépenses sans nature dite (FR-033).
	AskNature = fr.text("askNature")
	// TotalNoCredit : un total de journée ne se dit pas à crédit (FR-033, FR-034).
	TotalNoCredit = fr.text("totalNoCredit")
	// OnlyPast : on ne note que ce qui est déjà passé (FR-033).
	OnlyPast = fr.text("onlyPast")
)

var periodKeys = map[reporting.Period]string{
	reporting.Day: "period.day", reporting.Week: "period.week", reporting.Month: "period.month",
}

var kindKeys = map[entries.Kind]string{
	entries.Sale: "kind.sale", entries.Purchase: "kind.purchase",
	entries.BusinessExpense: "kind.businessExpense", entries.PersonalExpense: "kind.personalExpense",
	entries.Savings: "kind.savings",
}

// ConfirmCancel demande confirmation avant d'annuler une écriture (FR-008).
func ConfirmCancel(kind entries.Kind, amount money.Amount) string {
	return fr.text("confirmCancel", "kind", fr.text(kindKeys[kind]), "amount", amount.String())
}

// ClarifyAmount demande l'échelle d'un montant ambigu (FR-005).
func ClarifyAmount(heard money.Amount) string {
	return fr.text("clarifyAmount", "amount", heard.String())
}

// AskEach demande si le montant dit est le total ou le prix de chaque unité, quand une quantité est dite sans
// qu'on sache lequel : « 3 sacs de 20 000 » vaut 20 000 ou 60 000. On ne devine pas (NFR-003).
func AskEach(amount money.Amount) string {
	return fr.text("askEach", "amount", amount.String())
}

// Result formule prudemment le résultat d'une période (FR-011, NFR-015).
func Result(s reporting.Summary) string {
	when := fr.text(periodKeys[s.Period])
	switch {
	case !s.HasData:
		return fr.text("result.none", "when", when) + owed(s.ToCollect, s.ToPay)
	case s.Net < 0:
		return fr.text("result.loss", "when", when, "amount", (-s.Net).String()) + owed(s.ToCollect, s.ToPay)
	}
	return fr.text("result.gain", "when", when, "amount", s.Net.String()) + owed(s.ToCollect, s.ToPay)
}
