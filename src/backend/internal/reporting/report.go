package reporting

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"mamancompta/internal/entries"
)

// ProductLine est le détail d'un produit sur la période. MarginKnown est faux sans achat
// du même produit : on n'invente pas une marge (FR-040).
type ProductLine struct {
	Label       string
	Sales       entries.Amount
	Purchases   entries.Amount
	Margin      entries.Amount
	MarginKnown bool
}

// Report est le rapport d'activité d'une période (FR-040). Les montants sont ceux des
// opérations notées dans la période, crédits compris : c'est l'activité, pas la caisse.
type Report struct {
	Period    Period
	Sales     entries.Amount
	Purchases entries.Amount
	Expenses  entries.Amount
	Result    entries.Amount
	HasData   bool // faux : ne communiquer aucun chiffre (NFR-015)
	Products  []ProductLine
}

// BuildReport calcule le rapport de la période jusqu'à now, à la date de l'opération (FR-040).
// Le résultat = ventes − achats − dépenses professionnelles ; aucun appel au modèle (NFR-003).
func BuildReport(books Books, period Period, now time.Time) Report {
	from := startOf(period, now.UTC())
	return buildBetween(books, period, from, now)
}

// PeriodStart donne le premier jour de la période qui contient now (export et rapport partagent la règle).
func PeriodStart(period Period, now time.Time) time.Time { return startOf(period, now.UTC()) }

// buildBetween agrège les écritures dont le jour est dans [from, to].
func buildBetween(books Books, period Period, from, to time.Time) Report {
	r := Report{Period: period}
	byLabel := map[string]*ProductLine{}
	for _, e := range books.Entries {
		if day := e.Day(); day.Before(from) || day.After(to) {
			continue
		}
		switch e.Kind {
		case entries.Sale:
			product(byLabel, e.Label).Sales += e.Amount
			r.Sales += e.Amount
		case entries.Purchase:
			product(byLabel, e.Label).Purchases += e.Amount
			r.Purchases += e.Amount
		case entries.BusinessExpense:
			r.Expenses += e.Amount
		default:
			continue
		}
		r.HasData = true
	}
	r.Result = r.Sales - r.Purchases - r.Expenses
	r.Products = sortedProducts(byLabel)
	return r
}

// product retrouve ou crée la ligne d'un produit ; « Riz » et « riz » sont le même produit.
func product(byLabel map[string]*ProductLine, label string) *ProductLine {
	key := strings.ToLower(strings.TrimSpace(label))
	if byLabel[key] == nil {
		byLabel[key] = &ProductLine{Label: key}
	}
	return byLabel[key]
}

// sortedProducts calcule les marges et trie : marge décroissante, puis nom. Les produits
// sans marge connue passent après ceux qui en ont une.
func sortedProducts(byLabel map[string]*ProductLine) []ProductLine {
	lines := make([]ProductLine, 0, len(byLabel))
	for _, p := range byLabel {
		if p.Sales > 0 && p.Purchases > 0 {
			p.MarginKnown, p.Margin = true, p.Sales-p.Purchases
		}
		lines = append(lines, *p)
	}
	slices.SortFunc(lines, func(a, b ProductLine) int {
		if a.MarginKnown != b.MarginKnown {
			if a.MarginKnown {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(b.Margin, a.Margin), strings.Compare(a.Label, b.Label))
	})
	return lines
}
