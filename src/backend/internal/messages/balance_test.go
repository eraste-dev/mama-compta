package messages

import (
	"strings"
	"testing"

	"mamancompta/internal/reporting"
)

// NFR-015 : à perte, aucun « reste » n'est annoncé.
func TestBalanceWithLossAnnouncesNoRemainder(t *testing.T) {
	got := Balance(reporting.Balance{Sales: 100, Net: -50, Remaining: -50, HasData: true})
	if !strings.Contains(got, "dépensé plus") || strings.Contains(got, "il reste") {
		t.Fatal(got)
	}
}
