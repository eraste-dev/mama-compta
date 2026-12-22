package messages

import (
	"strings"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

// SettlementReading est un règlement relu avant confirmation (FR-034). Kind est la nature de
// l'opération réglée : une vente (on a payé la commerçante) ou un achat (elle a payé).
type SettlementReading struct {
	Kind   entries.Kind
	Amount money.Amount
	Who    string // facultatif
}

// ReadBackSettlement relit le règlement et demande confirmation.
func ReadBackSettlement(r SettlementReading) string {
	direction, who := "in", "anon"
	if r.Kind == entries.Purchase {
		direction = "out"
	}
	if r.Who != "" {
		who = "named"
	}
	return fr.text("settle."+direction+"."+who, "who", r.Who, "amount", r.Amount.String())
}

// SettlementOver dit qu'un règlement dépasse ce qui reste et propose le solde (FR-034).
func SettlementOver(kind entries.Kind, left money.Amount, who string) string {
	return fr.text("settle.over."+directionOf(kind), "amount", left.String(), "who", forWho(who))
}

// SettlementLeft confirme un règlement partiel et dit ce qui reste.
func SettlementLeft(kind entries.Kind, left money.Amount, who string) string {
	return fr.text("settle.left."+directionOf(kind), "amount", left.String(), "who", forWho(who))
}

// NoCredit dit qu'aucun crédit ne correspond. Avec un montant, il propose une vente comptant.
func NoCredit(amount money.Amount) string {
	if amount <= 0 {
		return fr.text("settle.noCredit")
	}
	return fr.text("settle.noCreditSale", "amount", amount.String())
}

// AskWho demande de qui il s'agit quand plusieurs personnes ont un crédit ouvert.
func AskWho(kind entries.Kind) string { return fr.text("settle.askWho." + directionOf(kind)) }

// AskCreditWho demande une seule fois le nom d'un crédit dit sans nom (FR-034).
func AskCreditWho(kind entries.Kind) string {
	return fr.text("settle.askCreditWho." + directionOf(kind))
}

// ConfirmCancelSettlement demande confirmation avant d'annuler un règlement (FR-008).
func ConfirmCancelSettlement(amount money.Amount, who string) string {
	return fr.text("settle.confirmCancel", "amount", amount.String(), "who", forWho(who))
}

// AskWhich demande quelle opération, en citant les restes dus.
func AskWhich(left []money.Amount) string {
	options := make([]string, len(left))
	for i, amount := range left {
		options[i] = amount.String()
	}
	return fr.text("settle.askWhich", "options", strings.Join(options, fr.text("settle.or")))
}

func directionOf(kind entries.Kind) string {
	if kind == entries.Purchase {
		return "out"
	}
	return "in"
}

func forWho(who string) string {
	if who == "" {
		return ""
	}
	return fr.text("settle.for", "who", who)
}
