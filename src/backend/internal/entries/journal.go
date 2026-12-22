package entries

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"mamancompta/internal/money"
)

// Journal enregistre, corrige et annule sans jamais effacer.
//
// Pattern : Command sur un journal en ajout seul.
type Journal struct {
	// mu rend atomique « vérifier puis ajouter » dans une seule instance ;
	// à plusieurs instances, la base devra porter une contrainte d'unicité.
	mu      sync.Mutex
	repo    Repository
	sources Sources
}

// NewJournal assemble un journal avec son stockage.
func NewJournal(repo Repository, sources Sources) *Journal {
	return &Journal{repo: repo, sources: sources}
}

// Record ajoute une écriture confirmée (FR-007, FR-009).
// Un même SourceID retourne l'écriture existante. Erreur : ErrInvalidDraft ou stockage.
func (j *Journal) Record(ctx context.Context, draft Draft) (Entry, error) {
	if !isValid(draft) {
		return Entry{}, ErrInvalidDraft
	}
	draft, err := j.prepare(draft)
	if err != nil {
		return Entry{}, err
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	history, err := j.History(ctx, draft.MerchantID)
	if err != nil {
		return Entry{}, err
	}
	sameSource := func(e Entry) bool { return draft.SourceID != "" && e.SourceID == draft.SourceID }
	if i := slices.IndexFunc(history, sameSource); i >= 0 {
		return history[i], nil
	}
	return j.appendAt(ctx, Entry{Draft: draft, RecordedAt: j.sources.Now().UTC()})
}

// History retourne toutes les lignes, y compris remplacées (audit, NFR-010).
func (j *Journal) History(ctx context.Context, merchantID string) ([]Entry, error) {
	history, err := j.repo.List(ctx, merchantID)
	if err != nil {
		return nil, fmt.Errorf("lecture du journal : %w", err)
	}
	return history, nil
}

// Active retourne les écritures en vigueur : ni remplacées ni annulées.
func (j *Journal) Active(ctx context.Context, merchantID string) ([]Entry, error) {
	history, err := j.History(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	replaced := map[string]bool{}
	for _, e := range history {
		replaced[e.Replaces] = true
	}
	return slices.DeleteFunc(history, func(e Entry) bool { return e.Cancelled || replaced[e.ID] }), nil
}

// appendAt attribue un identifiant puis ajoute la ligne.
func (j *Journal) appendAt(ctx context.Context, entry Entry) (Entry, error) {
	entry.ID = j.sources.NewID()
	if err := j.repo.Append(ctx, entry); err != nil {
		return Entry{}, fmt.Errorf("ajout au journal : %w", err)
	}
	return entry, nil
}

func isValid(d Draft) bool {
	hasKind := d.Kind >= Sale && d.Kind <= Savings
	hasAmount := d.Amount > 0 && d.Amount <= money.Max
	return d.MerchantID != "" && d.Author != "" && hasKind && hasAmount
}
