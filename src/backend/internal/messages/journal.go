package messages

import (
	"strings"

	"mamancompta/internal/entries"
)

// LastEntries dit les dernières opérations notées, de la plus récente à la plus ancienne, sans rien calculer
// ni écrire (FR-009). Le code répond depuis le journal : le modèle de conversation ne le voit pas, il ne
// pourrait que l'inventer. Une liste vide dit simplement que rien n'est noté.
func LastEntries(last []entries.Entry) string {
	if len(last) == 0 {
		return fr.text("journal.none")
	}
	var out strings.Builder
	out.WriteString(fr.text("journal.intro"))
	for _, entry := range last {
		credit := ""
		if entry.Payment == entries.Pending {
			credit = fr.text("journal.credit")
		}
		out.WriteString(fr.text("journal.item", "kind", ExportKind(entry.Kind), "amount", entry.Amount.String(), "credit", credit))
	}
	return out.String()
}
