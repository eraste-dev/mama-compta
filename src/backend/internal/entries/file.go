package entries

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
)

const filePermissions = 0o600 // lisible par le seul propriétaire

// FileRepository garde le journal dans un fichier JSON Lines, une écriture par ligne,
// en ajout seul : un ajout n'écrit qu'une ligne et force l'écriture sur le disque.
// Les règlements sont dans un second fichier voisin (file_settlements.go).
// Les lectures se font en mémoire. Convient à un seul processus (démonstration) ; le
// pilote passera à PostgreSQL derrière la même interface (ADR-005, ADR-006).
//
// Pattern : Repository (adaptateur de stockage), FR-009, FR-019, FR-034.
type FileRepository struct {
	mu              sync.Mutex
	path            string
	settlementsPath string
	memory          *MemoryRepository
}

// OpenFileRepository charge les fichiers s'ils existent, sinon part d'un journal vide.
// Erreur : fichier illisible ou ligne corrompue. Le démarrage s'arrête alors plutôt
// que de repartir d'un journal tronqué.
func OpenFileRepository(path string) (*FileRepository, error) {
	repo := &FileRepository{
		path: path, settlementsPath: path + settlementsSuffix, memory: NewMemoryRepository(),
	}
	err := readLines(path, func(line []byte) error {
		var entry Entry
		if err := json.Unmarshal(line, &entry); err != nil {
			return err
		}
		return repo.memory.Append(context.Background(), entry)
	})
	if err != nil {
		return nil, err
	}
	if err := repo.loadSettlements(); err != nil {
		return nil, err
	}
	return repo, nil
}

// Append implémente Repository : écrit sur le disque avant de garder en mémoire.
func (r *FileRepository) Append(ctx context.Context, entry Entry) error {
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := appendLine(r.path, line); err != nil {
		return err
	}
	return r.memory.Append(ctx, entry)
}

// List implémente Repository.
func (r *FileRepository) List(ctx context.Context, merchantID string) ([]Entry, error) {
	return r.memory.List(ctx, merchantID)
}

// Erase implémente Repository : réécrit les fichiers sans la commerçante, puis les
// remplace d'un seul geste pour ne jamais laisser un fichier à moitié écrit.
func (r *FileRepository) Erase(ctx context.Context, merchantID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.memory.Erase(ctx, merchantID); err != nil {
		return err
	}
	return errors.Join(r.rewrite(ctx), r.rewriteSettlements())
}

// rewrite réécrit tout le journal dans un fichier voisin puis le met à la place de l'ancien.
func (r *FileRepository) rewrite(_ context.Context) error {
	r.memory.mu.RLock()
	defer r.memory.mu.RUnlock()
	temp := r.path + ".tmp"
	//nolint:gosec // chemin choisi par l'exploitant
	file, err := os.OpenFile(temp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, filePermissions)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	var encodeErr error
	for _, entry := range r.memory.entries {
		if encodeErr = encoder.Encode(entry); encodeErr != nil {
			break
		}
	}
	if err := errors.Join(encodeErr, file.Sync(), file.Close()); err != nil {
		_ = os.Remove(temp)
		return err
	}
	return os.Rename(temp, r.path)
}
