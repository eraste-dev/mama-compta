package entries

import (
	"context"
	"slices"

	"mamancompta/internal/money"
)

// Correct remplace le montant d'une écriture par une nouvelle ligne tracée (FR-008, FR-021).
// La date d'origine est conservée pour que le résultat du jour reste juste.
// Erreurs : ErrInvalidDraft, ErrNotActive ou stockage.
func (j *Journal) Correct(ctx context.Context, change Change, amount Amount) (Entry, error) {
	if amount <= 0 || amount > money.Max {
		return Entry{}, ErrInvalidDraft
	}
	return j.replace(ctx, change, func(next *Entry) { next.Amount = amount })
}

// Cancel annule une écriture sans l'effacer (FR-008). Erreurs : ErrNotActive ou stockage.
func (j *Journal) Cancel(ctx context.Context, change Change) (Entry, error) {
	return j.replace(ctx, change, func(next *Entry) { next.Cancelled = true })
}

// replace n'agit que sur une écriture active de la commerçante désignée.
func (j *Journal) replace(ctx context.Context, change Change, edit func(*Entry)) (Entry, error) {
	if change.Author == "" {
		return Entry{}, ErrInvalidDraft
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	active, err := j.Active(ctx, change.MerchantID)
	if err != nil {
		return Entry{}, err
	}
	i := slices.IndexFunc(active, func(e Entry) bool { return e.ID == change.EntryID })
	if i < 0 {
		return Entry{}, ErrNotActive
	}
	// Les règlements pointent vers cette ligne : la remplacer les laisserait sans opération.
	settled, err := j.hasSettlements(ctx, change.MerchantID, change.EntryID)
	if err != nil {
		return Entry{}, err
	}
	if settled {
		return Entry{}, ErrHasSettlements
	}
	next := active[i]
	next.Replaces, next.Author, next.SourceID = next.ID, change.Author, ""
	edit(&next)
	return j.appendAt(ctx, next)
}
