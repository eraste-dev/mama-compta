package entries

import (
	"context"
	"fmt"
)

// Erase efface définitivement les écritures d'une commerçante (FR-019).
//
// Seule exception à l'ajout seul : le droit à l'effacement passe avant la piste d'audit
// (NFR-010). À n'appeler qu'après sa confirmation explicite.
func (j *Journal) Erase(ctx context.Context, merchantID string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.repo.Erase(ctx, merchantID); err != nil {
		return fmt.Errorf("effacement du journal : %w", err)
	}
	return nil
}
