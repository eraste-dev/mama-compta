package entries

import "context"

// Repository conserve les écritures. Aucune méthode de modification : ajout seul,
// hormis l'effacement demandé par la commerçante (FR-019).
//
// Pattern : Repository.
type Repository interface {
	// Append ajoute une écriture à la fin du journal.
	Append(ctx context.Context, entry Entry) error
	// List retourne les écritures d'une commerçante, dans l'ordre d'ajout.
	List(ctx context.Context, merchantID string) ([]Entry, error)
	// AppendSettlement ajoute un règlement (ou l'annulation d'un règlement), FR-034.
	AppendSettlement(ctx context.Context, settlement Settlement) error
	// ListSettlements retourne les règlements d'une commerçante, dans l'ordre d'ajout.
	ListSettlements(ctx context.Context, merchantID string) ([]Settlement, error)
	// Erase efface toutes les écritures et tous les règlements d'une commerçante.
	Erase(ctx context.Context, merchantID string) error
}
