package messages

import (
	"strings"
	"testing"

	"mamancompta/internal/entries"
	"mamancompta/internal/reporting"
)

func TestReportSpokenIsShortAndNamesTheBestProduct(t *testing.T) {
	r := reporting.Report{HasData: true, Sales: 120_000, Result: 31_000,
		Products: []reporting.ProductLine{{Label: "riz", Margin: 40_000, MarginKnown: true}}}
	got := ReportSpoken(r)
	if strings.Count(got, ".") > 3 || !strings.Contains(got, "riz") || !strings.Contains(got, "120") {
		t.Fatalf("phrase : %q", got)
	}
}

func TestReportSpokenSaysNothingNotedWithoutInventingFigures(t *testing.T) {
	if got := ReportSpoken(reporting.Report{}); strings.ContainsAny(got, "0123456789") {
		t.Fatalf("phrase : %q", got)
	}
}

func TestReportSpokenSaysALossWithoutNegativeNumber(t *testing.T) {
	got := ReportSpoken(reporting.Report{HasData: true, Sales: 1_000, Result: -4_000})
	if strings.Contains(got, "-") {
		t.Fatalf("phrase : %q", got)
	}
}

func TestObservationsGiveNoAdviceOnLoansSavingsOrPrices(t *testing.T) {
	banned := []string{"empruntez", "prêt", "placez", "placement", "augmentez", "baissez", "prix"}
	for _, o := range []reporting.Observation{
		{Rule: reporting.SoldAtLoss, Label: "poisson", Amount: 4_000}, {Rule: reporting.LateCredit, Amount: 15_000},
		{Rule: reporting.RisingExpenses, Amount: 3_000}, {Rule: reporting.BestProduct, Label: "riz", Amount: 40_000},
	} {
		text := strings.ToLower(Observation(o))
		for _, word := range banned {
			if text == "" || strings.Contains(text, word) {
				t.Errorf("règle %d : %q", o.Rule, text)
			}
		}
	}
}

func TestExportLabelsExistForEveryKind(t *testing.T) {
	for _, k := range []entries.Kind{entries.Sale, entries.Purchase, entries.BusinessExpense, entries.PersonalExpense, entries.Savings} {
		if ExportKind(k) == "" {
			t.Errorf("nature %d sans nom", k)
		}
	}
	if len(ExportHeader()) != 6 {
		t.Fatalf("titres : %v", ExportHeader())
	}
}
