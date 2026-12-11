package messages

import "mamancompta/internal/reporting"

// Balance dit le bilan du mois, prudemment et sans conseil (FR-012, NFR-015).
func Balance(b reporting.Balance) string {
	owing := owed(b.ToCollect, b.ToPay)
	switch {
	case !b.HasData:
		return fr.text("balance.none") + owing
	case b.Net < 0 || b.Remaining < 0:
		return fr.text("balance.loss", "sales", b.Sales.String()) + owing
	}
	return fr.text("balance.gain",
		"sales", b.Sales.String(), "net", b.Net.String(), "remaining", b.Remaining.String()) + owing
}
