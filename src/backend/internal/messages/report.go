package messages

import (
	"strings"

	"mamancompta/internal/entries"
	"mamancompta/internal/reporting"
)

// ReportSpoken dit le rapport à voix haute : court, trois phrases au plus (FR-040, FR-010).
// Sans écriture, il le dit sans inventer de chiffre (NFR-015).
func ReportSpoken(r reporting.Report) string {
	if !r.HasData {
		return fr.text("report.none")
	}
	key, result := "report.spoken", r.Result
	if r.Result < 0 {
		key, result = "report.spokenLoss", -r.Result
	}
	out := fr.text(key, "sales", r.Sales.String(), "result", result.String())
	if len(r.Products) > 0 && r.Products[0].MarginKnown && r.Products[0].Margin > 0 {
		out += fr.text("report.spokenBest", "label", r.Products[0].Label)
	}
	return out
}

// Observation formule un constat du rapport (FR-041) : une phrase du catalogue, sans reproche
// ni conseil de placement, de crédit ou de prix.
func Observation(o reporting.Observation) string {
	amount := o.Amount.String()
	switch o.Rule {
	case reporting.SoldAtLoss:
		return fr.text("observe.loss", "label", o.Label, "amount", amount)
	case reporting.LateCredit:
		return fr.text("observe.late", "amount", amount)
	case reporting.RisingExpenses:
		return fr.text("observe.rising", "amount", amount)
	case reporting.BestProduct:
		return fr.text("observe.best", "label", o.Label, "amount", amount)
	}
	return ""
}

// ExportKind donne le nom d'une nature d'écriture dans un fichier exporté (FR-022).
func ExportKind(kind entries.Kind) string {
	names := map[entries.Kind]string{
		entries.Sale: "sale", entries.Purchase: "purchase", entries.BusinessExpense: "businessExpense",
		entries.PersonalExpense: "personalExpense", entries.Savings: "savings",
	}
	return fr.text("export.kind." + names[kind])
}

// ExportState dit si une opération est réglée ou reste à régler.
func ExportState(pending bool) string {
	if pending {
		return fr.text("export.state.pending")
	}
	return fr.text("export.state.paid")
}

// ExportHeader donne les titres des colonnes du fichier CSV.
func ExportHeader() []string { return strings.Split(fr.text("export.header"), ";") }

// ExportNotice est la mention « non audité » des documents exportés (FR-022).
func ExportNotice() string { return fr.text("export.unaudited") }
