package messages

import (
	"testing"

	"mamancompta/internal/reporting"
)

// FR-032 : un bilan nominal dit ventes, dépenses et reste, sans conseil.
func TestDigestSaysSalesExpensesAndRemainder(t *testing.T) {
	got := Digest(reporting.EveningSummary{Sales: 65_000, Expenses: 45_000, Net: 20_000, HasData: true}, false)
	mustContain(t, got, "vendu 65 000 francs", "dépensé 45 000 francs", "environ 20 000 francs")
}

// FR-032, NFR-015 : rien noté, aucun montant, et une invitation.
func TestDigestWithNothingNotedHasNoAmount(t *testing.T) {
	got := Digest(reporting.EveningSummary{ToCollect: 5_000}, false)
	mustContain(t, got, "ni vente ni dépense", "vos ventes de la journée")
	if containsDigit(got) {
		t.Fatalf("montant dans %q", got)
	}
}

// FR-033 : une estimation garde son « environ ».
func TestDigestKeepsApproximately(t *testing.T) {
	got := Digest(reporting.EveningSummary{Sales: 25_000, Net: 25_000, HasData: true, Estimated: true}, false)
	mustContain(t, got, "environ 25 000 francs")
}

// FR-034 : le reste dû est dit à part.
func TestDigestSaysWhatIsLeftToCollect(t *testing.T) {
	got := Digest(reporting.EveningSummary{Sales: 40_000, Net: 40_000, HasData: true, ToCollect: 15_000}, false)
	mustContain(t, got, "15 000 francs restent à encaisser")
}

func TestDigestWithOnlyACreditSaysNothingWasCollected(t *testing.T) {
	got := Digest(reporting.EveningSummary{HasData: true, ToCollect: 15_000}, false)
	mustContain(t, got, "rien encaissé", "15 000 francs restent à encaisser")
}

// FR-014, D7 : la dépense personnelle est dite sans jugement.
func TestDigestSaysPersonalExpensesApart(t *testing.T) {
	got := Digest(reporting.EveningSummary{Sales: 50_000, Net: 50_000, Personal: 45_000, HasData: true}, false)
	mustContain(t, got, "environ 50 000 francs", "À part", "45 000 francs pour la maison")
}

func TestDigestRemindsAWaitingConfirmation(t *testing.T) {
	got := Digest(reporting.EveningSummary{Sales: 30_000, Net: 30_000, HasData: true}, true)
	mustContain(t, got, "attend votre confirmation")
}

func TestDigestSaysALoss(t *testing.T) {
	got := Digest(reporting.EveningSummary{Sales: 10_000, Expenses: 30_000, Net: -20_000, HasData: true}, false)
	mustContain(t, got, "environ 20 000 francs de plus")
}

func TestDigestCommandMessages(t *testing.T) {
	mustContain(t, AskStopDigest, "arrête le bilan du soir")
	mustContain(t, DigestStopped, "plus de bilan")
	mustContain(t, DigestResumed, "chaque soir")
	mustContain(t, AskDigestHour(20), "20 heures", "C'est bien ça")
	mustContain(t, DigestHourSet(20), "20 heures")
}

func containsDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}
