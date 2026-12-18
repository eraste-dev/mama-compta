package messages

import (
	"time"

	"mamancompta/internal/money"
)

// PDFTexts réunit les mots du rapport PDF (FR-022). Ils viennent du catalogue : aucun texte dans le code d'export.
type PDFTexts struct {
	Title, Sales, Purchases, Expenses, Result       string
	Products, Product, SalesCol, PurchasesCol       string
	MarginCol, MarginUnknown, Observations, Nothing string
	Unaudited                                       string
}

// ExportPDFTexts donne les mots du rapport PDF.
func ExportPDFTexts() PDFTexts {
	return PDFTexts{
		Title: fr.text("export.pdf.title"), Sales: fr.text("export.pdf.sales"), Purchases: fr.text("export.pdf.purchases"),
		Expenses: fr.text("export.pdf.expenses"), Result: fr.text("export.pdf.result"),
		Products: fr.text("export.pdf.products"), Product: fr.text("export.pdf.product"),
		SalesCol: fr.text("export.pdf.salesCol"), PurchasesCol: fr.text("export.pdf.purchasesCol"),
		MarginCol: fr.text("export.pdf.marginCol"), MarginUnknown: fr.text("export.pdf.marginUnknown"),
		Observations: fr.text("export.pdf.observations"), Nothing: fr.text("export.pdf.nothing"),
		Unaudited: fr.text("export.unaudited"),
	}
}

// ExportPeriod dit la période couverte par un document exporté.
func ExportPeriod(from, to time.Time) string {
	return fr.text("export.pdf.period", "from", from.Format("02/01/2006"), "to", to.Format("02/01/2006"))
}

// ExportAmount écrit un montant en francs, avec séparateur de milliers.
func ExportAmount(a money.Amount) string { return fr.text("export.pdf.currency", "amount", a.String()) }
