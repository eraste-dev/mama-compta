package export

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/reporting"
)

func sample() PDFInput {
	return PDFInput{
		Report: reporting.Report{
			HasData: true, Sales: 120_000, Purchases: 84_000, Expenses: 5_000, Result: 31_000,
			Products: []reporting.ProductLine{
				{Label: "riz", Sales: 100_000, Purchases: 60_000, Margin: 40_000, MarginKnown: true},
				{Label: "piment", Sales: 3_000},
			},
		},
		Observations: []string{"Ce mois-ci, poisson a coûté 4 000 francs de plus qu'il n'a rapporté."},
		From:         time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
	}
}

func render(t *testing.T, in PDFInput) string {
	t.Helper()
	var out bytes.Buffer
	if err := WritePDF(&out, in); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// FR-022 : un vrai PDF, avec le rapport, la marge par produit et la mention « non audité ».
func TestPDFHoldsTheReportTheMarginAndTheUnauditedNotice(t *testing.T) {
	got := render(t, sample())
	if !strings.HasPrefix(got, "%PDF-") || !strings.Contains(got, "%%EOF") {
		t.Fatal("ce n'est pas un PDF")
	}
	for _, want := range []string{"120 000 F", "31 000 F", "riz", "40 000 F", "marge inconnue", "non aud", "01/12/2026", "poisson"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q absent du document", want)
		}
	}
}

func TestPDFWithoutDataSaysNothingIsNotedWithoutFigures(t *testing.T) {
	in := sample()
	in.Report = reporting.Report{}
	in.Observations = nil
	got := render(t, in)
	if !strings.Contains(got, "Rien n'a") || strings.Contains(got, "120 000") || !strings.Contains(got, "non aud") {
		t.Fatalf("document : %q", got)
	}
}

// NFR-005 : le document ne porte jamais un identifiant ; seules les données du rapport y figurent.
func TestPDFNeverContainsInternalReferences(t *testing.T) {
	in := sample()
	in.Report.Products[0].Label = "riz"
	if got := render(t, in); strings.Contains(got, "SECRET") || strings.Contains(got, "merchant") {
		t.Fatal("référence interne dans le document")
	}
}

// Un libellé très long ou plein de caractères hors alphabet ne casse pas le document.
func TestPDFSurvivesLongAndUnusualLabels(t *testing.T) {
	in := sample()
	in.Report.Products = append(in.Report.Products, reporting.ProductLine{Label: strings.Repeat("é", 300) + "日本語\u202f(", Sales: 1})
	if got := render(t, in); !strings.HasPrefix(got, "%PDF-") {
		t.Fatal("document invalide")
	}
}

func TestPDFSpansSeveralPagesWhenThereAreManyProducts(t *testing.T) {
	in := sample()
	for i := 0; i < 120; i++ {
		in.Report.Products = append(in.Report.Products, reporting.ProductLine{Label: "p" + strings.Repeat("x", i%5), Sales: 1_000})
	}
	if got := render(t, in); strings.Count(got, "/Type /Page\n") < 2 {
		t.Fatal("un seul page pour 120 produits")
	}
}
