package export

import (
	"io"
	"time"

	"github.com/go-pdf/fpdf"

	"mamancompta/internal/messages"
	"mamancompta/internal/reporting"
)

const (
	maxProducts  = 200 // au-delà, la page ne se lit plus
	maxLabelRune = 28  // un libellé plus long déborderait de sa colonne
	pageMargin   = 18.0
	rowHeight    = 7.0
)

// PDFInput est ce que le document reprend : le rapport calculé par le code, les observations déjà formulées
// et la période. Rien d'autre : jamais un identifiant ni un numéro (NFR-005).
type PDFInput struct {
	Report       reporting.Report
	Observations []string
	From, To     time.Time
}

// WritePDF écrit le rapport d'activité en PDF : chiffres, marge par produit, observations et la mention « non audité »
// (FR-022). Le document est écrit dans w puis oublié : le serveur n'en garde aucune copie.
//
// Bibliothèque : go-pdf/fpdf (MIT, sans dépendance, Go pur). Les polices de base ne lisent que le latin d'Europe de
// l'Ouest : le texte passe par un traducteur, et ce qui n'existe pas dans cet alphabet devient « ? ».
func WritePDF(w io.Writer, in PDFInput) error {
	words := messages.ExportPDFTexts()
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetCompression(false) // le document est petit ; en clair, il se teste et se vérifie
	pdf.SetMargins(pageMargin, pageMargin, pageMargin)
	pdf.SetAutoPageBreak(true, pageMargin)
	text := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 10, text(words.Title), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 6, text(messages.ExportPeriod(in.From, in.To)), "", 1, "L", false, 0, "")
	pdf.Ln(6)

	if !in.Report.HasData {
		pdf.SetFont("Helvetica", "", 12)
		pdf.MultiCell(0, rowHeight, text(words.Nothing), "", "L", false)
	} else {
		figures(pdf, text, words, in.Report)
		products(pdf, text, words, in.Report)
		notes(pdf, text, words, in.Observations)
	}
	pdf.SetY(-pageMargin - 6)
	pdf.SetFont("Helvetica", "I", 9)
	pdf.MultiCell(0, 5, text(words.Unaudited), "", "L", false)
	return pdf.Output(w)
}

func figures(pdf *fpdf.Fpdf, text func(string) string, words messages.PDFTexts, r reporting.Report) {
	rows := []struct {
		label string
		value string
		bold  bool
	}{
		{words.Sales, messages.ExportAmount(r.Sales), false}, {words.Purchases, messages.ExportAmount(r.Purchases), false},
		{words.Expenses, messages.ExportAmount(r.Expenses), false}, {words.Result, messages.ExportAmount(r.Result), true},
	}
	for _, row := range rows {
		style := ""
		if row.bold {
			style = "B"
		}
		pdf.SetFont("Helvetica", style, 12)
		pdf.CellFormat(110, rowHeight, text(row.label), "", 0, "L", false, 0, "")
		pdf.CellFormat(0, rowHeight, text(row.value), "", 1, "R", false, 0, "")
	}
	pdf.Ln(6)
}

func products(pdf *fpdf.Fpdf, text func(string) string, words messages.PDFTexts, r reporting.Report) {
	if len(r.Products) == 0 {
		return
	}
	pdf.SetFont("Helvetica", "B", 13)
	pdf.CellFormat(0, 8, text(words.Products), "", 1, "L", false, 0, "")
	widths := []float64{62, 38, 38, 36}
	head := []string{words.Product, words.SalesCol, words.PurchasesCol, words.MarginCol}
	pdf.SetFont("Helvetica", "B", 10)
	for i, h := range head {
		pdf.CellFormat(widths[i], rowHeight, text(h), "B", 0, align(i), false, 0, "")
	}
	pdf.Ln(-1)
	pdf.SetFont("Helvetica", "", 10)
	for i, p := range r.Products {
		if i == maxProducts {
			break
		}
		margin := words.MarginUnknown
		if p.MarginKnown {
			margin = messages.ExportAmount(p.Margin)
		}
		cells := []string{shorten(p.Label), messages.ExportAmount(p.Sales), messages.ExportAmount(p.Purchases), margin}
		for j, c := range cells {
			pdf.CellFormat(widths[j], rowHeight, text(c), "", 0, align(j), false, 0, "")
		}
		pdf.Ln(-1)
	}
	pdf.Ln(4)
}

func notes(pdf *fpdf.Fpdf, text func(string) string, words messages.PDFTexts, list []string) {
	if len(list) == 0 {
		return
	}
	pdf.SetFont("Helvetica", "B", 13)
	pdf.CellFormat(0, 8, text(words.Observations), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 11)
	for _, n := range list {
		pdf.MultiCell(0, 6, text("- "+n), "", "L", false)
	}
}

// align : la première colonne à gauche, les montants à droite.
func align(column int) string {
	if column == 0 {
		return "L"
	}
	return "R"
}

// shorten coupe un libellé trop long sans casser un caractère.
func shorten(label string) string {
	runes := []rune(label)
	if len(runes) <= maxLabelRune {
		return label
	}
	return string(runes[:maxLabelRune-1]) + "…"
}
