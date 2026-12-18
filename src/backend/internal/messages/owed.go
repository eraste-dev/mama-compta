package messages

import (
	"strings"

	"mamancompta/internal/money"
)

// Owed répond à « combien on me doit ? » : le reste à encaisser et à payer, sans conseil (FR-034, NFR-015).
// Quand rien n'est dû, il le dit simplement plutôt que de se taire.
func Owed(toCollect, toPay money.Amount) string {
	if toCollect == 0 && toPay == 0 {
		return fr.text("owed.none")
	}
	return strings.TrimSpace(owed(toCollect, toPay))
}
