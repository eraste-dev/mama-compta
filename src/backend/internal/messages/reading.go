package messages

import (
	"strconv"
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

// Reading est ce que le système relit avant de demander confirmation (FR-006). Tout ce qui
// change le sens d'une opération y figure : le crédit (FR-034) et le jour (FR-033) ne sont
// jamais passés sous silence.
type Reading struct {
	Kind    entries.Kind
	Amount  money.Amount
	Pending bool   // à crédit
	Who     string // client ou fournisseur, facultatif
	When    string // jour dit, vide pour aujourd'hui (voir DayPhrase)
	// Estimated : montant approximatif, toujours relu « environ » (FR-033, D3).
	Estimated bool
	// DayTotal : total approximatif de toute une journée, et non une opération (FR-033).
	DayTotal bool
}

// ReadBack relit la nature, le montant et ce qui en change le sens, puis demande confirmation.
// La nature est dite pour qu'un achat pris pour une vente soit refusé.
func ReadBack(r Reading) string {
	if r.DayTotal {
		return fr.text("readBack.total", "kind", fr.text(totalKeys[r.Kind]),
			"amount", r.Amount.String(), "details", details(r))
	}
	kind := fr.text(kindKeys[r.Kind])
	if r.Pending {
		kind += fr.text("credit.suffix")
	}
	template := "readBack"
	if r.Estimated {
		template = "readBack.estimated"
	}
	return fr.text(template, "kind", kind, "amount", r.Amount.String(), "details", details(r))
}

var totalKeys = map[entries.Kind]string{
	entries.Sale: "kind.total.sale", entries.Purchase: "kind.total.purchase",
	entries.BusinessExpense: "kind.total.businessExpense",
	entries.PersonalExpense: "kind.total.personalExpense",
	entries.Savings:         "kind.total.savings",
}

// NotedEstimated confirme une estimation : le mot « environ » n'est jamais retiré (FR-033, D3).
func NotedEstimated(amount money.Amount) string {
	return fr.text("notedEstimated", "amount", amount.String())
}

// AlreadyNoted dit que le total donné ne dépasse pas ce qui est déjà noté : rien n'est ajouté.
func AlreadyNoted(existing money.Amount, when string) string {
	if when == "" {
		when = fr.text("when.today")
	}
	return fr.text("alreadyNoted", "existing", existing.String(), "when", when)
}

// AddDifference propose d'ajouter seulement la différence, pour ne pas compter deux fois (D3).
func AddDifference(existing, difference money.Amount) string {
	return fr.text("addDifference", "existing", existing.String(), "diff", difference.String())
}

// details assemble le tiers et le jour, chacun introduit par une virgule.
func details(r Reading) string {
	var out string
	if r.Who != "" {
		key := "detail.who.sale"
		if r.Kind == entries.Purchase {
			key = "detail.who.purchase"
		}
		out += fr.text(key, "who", r.Who)
	}
	if r.When != "" {
		out += fr.text("detail.when", "when", r.When)
	}
	return out
}

// NotedCredit confirme un crédit et dit ce qu'il reste à encaisser (vente) ou à payer (achat).
func NotedCredit(kind entries.Kind, amount money.Amount) string {
	key := "notedCredit.sale"
	if kind == entries.Purchase {
		key = "notedCredit.purchase"
	}
	return fr.text(key, "amount", amount.String())
}

// DayPhrase dit un jour passé : « hier, mercredi 9 décembre ». Vide pour aujourd'hui.
func DayPhrase(day, today time.Time) string {
	date := dateText(day, today)
	switch ago := int(today.Sub(day).Hours() / 24); {
	case ago <= 0:
		return ""
	case ago == 1:
		return fr.text("day.yesterday") + ", " + date
	case ago == 2:
		return fr.text("day.dayBefore") + ", " + date
	}
	return date
}

// dateText écrit « mercredi 9 décembre », avec l'année si ce n'est pas l'année en cours.
func dateText(day, today time.Time) string {
	text := fr.text("day.format",
		"weekday", fr.text("weekday."+strconv.Itoa(int(day.Weekday()))),
		"day", strconv.Itoa(day.Day()),
		"month", fr.text("month."+strconv.Itoa(int(day.Month()))))
	if day.Year() != today.Year() {
		text += " " + strconv.Itoa(day.Year())
	}
	return text
}

// owed dit ce qui reste dû, sans jugement ni conseil (FR-034, NFR-015). Vide si rien n'est dû.
func owed(toCollect, toPay money.Amount) string {
	var out string
	if toCollect > 0 {
		out += fr.text("owed.collect", "amount", toCollect.String())
	}
	if toPay > 0 {
		out += fr.text("owed.pay", "amount", toPay.String())
	}
	return out
}
