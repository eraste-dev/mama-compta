package entries

import (
	"context"
	"fmt"
	"slices"
)

// Settle règle tout ou partie d'une vente ou d'un achat à crédit par une nouvelle ligne
// liée (FR-034, D1). Un même SourceID retourne le règlement existant.
// Erreurs : ErrInvalidDraft, ErrNotActive, ErrNotPending, ErrFutureDate,
// ErrExceedsRemaining ou stockage.
func (j *Journal) Settle(ctx context.Context, req SettleRequest) (Settlement, error) {
	if !validRequest(req) {
		return Settlement{}, ErrInvalidDraft
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	history, err := j.settlementHistory(ctx, req.MerchantID)
	if err != nil {
		return Settlement{}, err
	}
	if known, ok := bySource(history, req.SourceID); ok {
		return known, nil
	}
	entry, err := j.pendingEntry(ctx, req.MerchantID, req.EntryID)
	if err != nil {
		return Settlement{}, err
	}
	day, err := j.settlementDay(req, entry)
	if err != nil {
		return Settlement{}, err
	}
	if req.Amount > remainingOf(entry, activeSettlements(history)) {
		return Settlement{}, ErrExceedsRemaining
	}
	return j.appendSettlement(ctx, Settlement{
		MerchantID: req.MerchantID, EntryID: entry.ID, Amount: req.Amount, OccurredOn: day,
		Author: req.Author, SourceID: req.SourceID,
	})
}

// Remaining retourne ce qui reste à encaisser ou à payer sur une opération à crédit.
// Erreurs : ErrNotActive, ErrNotPending ou stockage.
func (j *Journal) Remaining(ctx context.Context, merchantID, entryID string) (Amount, error) {
	entry, err := j.pendingEntry(ctx, merchantID, entryID)
	if err != nil {
		return 0, err
	}
	history, err := j.settlementHistory(ctx, merchantID)
	if err != nil {
		return 0, err
	}
	return remainingOf(entry, activeSettlements(history)), nil
}

// Settlements retourne les règlements en vigueur : ni annulés ni remplacés.
func (j *Journal) Settlements(ctx context.Context, merchantID string) ([]Settlement, error) {
	history, err := j.settlementHistory(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	return activeSettlements(history), nil
}

// CancelSettlement annule un règlement par une nouvelle ligne : le reste dû est rétabli,
// rien n'est effacé (FR-008, NFR-010). Erreurs : ErrInvalidDraft, ErrNotActive ou stockage.
func (j *Journal) CancelSettlement(ctx context.Context, change SettlementChange) (Settlement, error) {
	if change.Author == "" {
		return Settlement{}, ErrInvalidDraft
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	active, err := j.Settlements(ctx, change.MerchantID)
	if err != nil {
		return Settlement{}, err
	}
	i := slices.IndexFunc(active, func(s Settlement) bool { return s.ID == change.SettlementID })
	if i < 0 {
		return Settlement{}, ErrNotActive
	}
	next := active[i]
	next.Replaces, next.Author, next.SourceID, next.Cancelled = next.ID, change.Author, "", true
	return j.appendSettlement(ctx, next)
}

// hasSettlements dit si des règlements en vigueur existent pour cette opération.
func (j *Journal) hasSettlements(ctx context.Context, merchantID, entryID string) (bool, error) {
	active, err := j.Settlements(ctx, merchantID)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(active, func(s Settlement) bool { return s.EntryID == entryID }), nil
}

func (j *Journal) settlementHistory(ctx context.Context, merchantID string) ([]Settlement, error) {
	history, err := j.repo.ListSettlements(ctx, merchantID)
	if err != nil {
		return nil, fmt.Errorf("lecture des règlements : %w", err)
	}
	return history, nil
}

func (j *Journal) appendSettlement(ctx context.Context, s Settlement) (Settlement, error) {
	s.ID, s.RecordedAt = j.sources.NewID(), j.sources.Now().UTC()
	if err := j.repo.AppendSettlement(ctx, s); err != nil {
		return Settlement{}, fmt.Errorf("ajout du règlement : %w", err)
	}
	return s, nil
}
