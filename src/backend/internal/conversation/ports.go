package conversation

import (
	"context"

	"mamancompta/internal/entries"
	"mamancompta/internal/profile"
	"mamancompta/internal/review"
)

// Ledger est ce que la conversation attend du journal : le moteur ne connaît que ces
// six gestes, ce qui permet de le tester avec un faux journal et de changer de
// stockage sans le toucher (principes D et I de SOLID).
//
// Pattern : Port (côté consommateur), satisfait par *entries.Journal.
type Ledger interface {
	Active(ctx context.Context, merchantID string) ([]entries.Entry, error)
	Settlements(ctx context.Context, merchantID string) ([]entries.Settlement, error)
	Settle(ctx context.Context, req entries.SettleRequest) (entries.Settlement, error)
	CancelSettlement(ctx context.Context, change entries.SettlementChange) (entries.Settlement, error)
	Record(ctx context.Context, draft entries.Draft) (entries.Entry, error)
	Cancel(ctx context.Context, change entries.Change) (entries.Entry, error)
	Erase(ctx context.Context, merchantID string) error
}

var _ Ledger = (*entries.Journal)(nil)

// Profiles est ce que la conversation attend du stockage des profils (FR-032).
//
// Pattern : Port (côté consommateur), satisfait par profile.Repository.
type Profiles interface {
	Enroll(ctx context.Context, merchantID string) (profile.Profile, error)
	Save(ctx context.Context, p profile.Profile) error
	Erase(ctx context.Context, merchantID string) error
}

var _ Profiles = profile.Repository(nil)

// Reviewer reçoit les vocaux à faire vérifier par une personne (FR-016). Il ne crée
// aucune écriture : la conversation ne lui confie que du texte.
//
// Pattern : Port (côté consommateur), satisfait par *review.Queue.
type Reviewer interface {
	Submit(ctx context.Context, submission review.Submission) (review.Item, error)
}

var _ Reviewer = (*review.Queue)(nil)
