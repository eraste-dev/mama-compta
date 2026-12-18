// Package export produit les fichiers que la commerçante emporte : rien n'est conservé (FR-022).
package export

import (
	"encoding/csv"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/reporting"
)

// WriteCSV écrit une ligne par écriture de la période : date, nature, produit, montant, personne, état.
// Les montants sont des entiers de francs. Aucun identifiant ni numéro n'est écrit (NFR-005), et
// toute cellule qui pourrait être lue comme une formule est neutralisée (injection CSV).
// Le séparateur est « ; » pour que le tableur français l'ouvre sans réglage.
func WriteCSV(w io.Writer, books reporting.Books, period reporting.Period, now time.Time) error {
	out := csv.NewWriter(w)
	out.Comma = ';'
	if err := out.Write(messages.ExportHeader()); err != nil {
		return err
	}
	from := reporting.PeriodStart(period, now)
	for _, e := range sorted(books.Entries) {
		if day := e.Day(); day.Before(from) || day.After(now) {
			continue
		}
		if err := out.Write(row(e, books.Settlements)); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

// sorted classe du plus ancien au plus récent, sans toucher à la liste reçue.
func sorted(list []entries.Entry) []entries.Entry {
	copied := slices.Clone(list)
	slices.SortStableFunc(copied, func(a, b entries.Entry) int { return a.Day().Compare(b.Day()) })
	return copied
}

func row(e entries.Entry, settlements []entries.Settlement) []string {
	pending := e.Payment == entries.Pending && entries.LeftToSettle(e, settlements) > 0
	return []string{
		e.Day().Format(time.DateOnly), messages.ExportKind(e.Kind), safe(e.Label),
		strconv.FormatInt(int64(e.Amount), 10), safe(e.Counterparty), messages.ExportState(pending),
	}
}

// safe neutralise une cellule qui commence par un caractère de formule.
func safe(cell string) string {
	if strings.ContainsAny(cell[:min(1, len(cell))], "=+-@\t\r") {
		return "'" + cell
	}
	return cell
}
