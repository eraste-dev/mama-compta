package reporting

import (
	"slices"
	"time"

	"mamancompta/internal/entries"
)

// Rule identifie une règle d'observation. L'ordre des valeurs est l'ordre d'utilité (FR-041).
type Rule int

// Règles fixes : aucune ne vient du modèle de langage (NFR-003), aucune ne conseille un
// placement, un crédit ou un prix (périmètre MVP).
const (
	SoldAtLoss Rule = iota + 1
	LateCredit
	RisingExpenses
	BestProduct
)

const (
	// maxObservations : au-delà, la commerçante n'en lit plus aucune.
	maxObservations = 3
	// lateAfterDays : un crédit client noté depuis plus longtemps est rappelé.
	lateAfterDays = 14
	// risingPercent : hausse des dépenses, à période précédente comparable, qui vaut une phrase.
	risingPercent = 20
)

// Observation est un constat, sans reproche. Le code fournit les faits (produit, montant,
// jours) ; la phrase vient du catalogue de messages.
type Observation struct {
	Rule   Rule
	Label  string
	Amount entries.Amount
	Days   int
}

// Observe applique les règles au rapport et garde les trois premières, les plus utiles d'abord (FR-041).
func Observe(books Books, report Report, now time.Time) []Observation {
	if !report.HasData {
		return nil
	}
	found := slices.Concat(lossesOf(report), lateCreditOf(books, now), risingOf(books, report, now), bestOf(report))
	if len(found) > maxObservations {
		found = found[:maxObservations]
	}
	return found
}

// lossesOf signale le produit qui a coûté plus qu'il n'a rapporté (le pire d'abord).
func lossesOf(report Report) []Observation {
	var worst *ProductLine
	for i, p := range report.Products {
		if p.MarginKnown && p.Margin < 0 && (worst == nil || p.Margin < worst.Margin) {
			worst = &report.Products[i]
		}
	}
	if worst == nil {
		return nil
	}
	return []Observation{{Rule: SoldAtLoss, Label: worst.Label, Amount: -worst.Margin}}
}

// bestOf signale le produit qui rapporte le plus, seulement si sa marge est positive.
func bestOf(report Report) []Observation {
	if len(report.Products) == 0 || !report.Products[0].MarginKnown || report.Products[0].Margin <= 0 {
		return nil
	}
	return []Observation{{Rule: BestProduct, Label: report.Products[0].Label, Amount: report.Products[0].Margin}}
}

// lateCreditOf rappelle le total des ventes à crédit non réglées, notées il y a plus de 14 jours.
func lateCreditOf(books Books, now time.Time) []Observation {
	var total entries.Amount
	oldest := 0
	for _, e := range books.Entries {
		if e.Kind != entries.Sale || e.Payment != entries.Pending {
			continue
		}
		days := int(now.Sub(e.Day()).Hours() / 24)
		if left := entries.LeftToSettle(e, books.Settlements); days > lateAfterDays && left > 0 {
			total += left
			oldest = max(oldest, days)
		}
	}
	if total == 0 {
		return nil
	}
	return []Observation{{Rule: LateCredit, Amount: total, Days: oldest}}
}

// risingOf signale des dépenses en hausse nette sur la période précédente complète.
func risingOf(books Books, report Report, now time.Time) []Observation {
	from := startOf(report.Period, now.UTC())
	before := buildBetween(books, report.Period, previousStart(report.Period, from), from.AddDate(0, 0, -1))
	if before.Expenses == 0 || report.Expenses*100 < before.Expenses*(100+risingPercent) {
		return nil
	}
	return []Observation{{Rule: RisingExpenses, Amount: report.Expenses - before.Expenses}}
}

// previousStart donne le début de la période précédente.
func previousStart(period Period, from time.Time) time.Time {
	if period == Month {
		return from.AddDate(0, -1, 0)
	}
	return from.AddDate(0, 0, -7)
}
