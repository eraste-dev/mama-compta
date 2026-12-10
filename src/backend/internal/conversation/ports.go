package conversation

import (
	"context"

	"mamancompta/internal/entries"
)

// Ledger est ce que la conversation attend du journal : le moteur ne connaît que ces
// quatre gestes, ce qui permet de le tester avec un faux journal et de changer de
// stockage sans le toucher (principes D et I de SOLID).
//
// Pattern : Port (côté consommateur), satisfait par *entries.Journal.
type Ledger interface {
	Active(ctx context.Context, merchantID string) ([]entries.Entry, error)
	Record(ctx context.Context, draft entries.Draft) (entries.Entry, error)
	Cancel(ctx context.Context, change entries.Change) (entries.Entry, error)
	Erase(ctx context.Context, merchantID string) error
}

var _ Ledger = (*entries.Journal)(nil)
