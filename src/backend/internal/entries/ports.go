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
	// Erase efface toutes les écritures d'une commerçante.
	Erase(ctx context.Context, merchantID string) error
}
