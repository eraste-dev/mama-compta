package entries

import "context"

// Repository conserve les écritures. Aucune méthode de modification : ajout seul.
//
// Pattern : Repository.
type Repository interface {
	// Append ajoute une écriture à la fin du journal.
	Append(ctx context.Context, entry Entry) error
	// List retourne les écritures d'une commerçante, dans l'ordre d'ajout.
	List(ctx context.Context, merchantID string) ([]Entry, error)
}
