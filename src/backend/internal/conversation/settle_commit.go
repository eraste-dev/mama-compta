package conversation

import (
	"context"
	"errors"

	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
)

// commitSettlement écrit le règlement après le « oui » (FR-007, FR-034). Si le crédit a changé
// entre-temps, on n'écrit rien et on fait redire, plutôt que de régler une autre opération.
func (e *Engine) commitSettlement(ctx context.Context, s *session, msg Message) (string, error) {
	current := *s.proposal
	credit := *current.settle
	_, err := e.journal.Settle(ctx, entries.SettleRequest{
		MerchantID: msg.MerchantID, EntryID: credit.entry.ID, Amount: current.pending.Amount,
		SourceID: msg.ID, Author: msg.MerchantID,
	})
	if errors.Is(err, entries.ErrExceedsRemaining) || errors.Is(err, entries.ErrNotActive) ||
		errors.Is(err, entries.ErrNotPending) {
		s.proposal = nil
		return messages.Repeat, nil
	}
	if err != nil {
		return "", err
	}
	s.proposal = nil
	if left := credit.left - current.pending.Amount; left > 0 {
		return messages.SettlementLeft(credit.entry.Kind, left, credit.entry.Counterparty), nil
	}
	return messages.Noted, nil
}
