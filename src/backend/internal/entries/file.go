package entries

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
)

const filePermissions = 0o600 // lisible par le seul propriétaire

// FileRepository garde le journal dans un fichier JSON Lines, une écriture par ligne,
// en ajout seul : un ajout n'écrit qu'une ligne et force l'écriture sur le disque.
// Les lectures se font en mémoire. Convient à un seul processus (démonstration) ; le
// pilote passera à PostgreSQL derrière la même interface (ADR-005).
//
// Pattern : Repository (adaptateur de stockage), FR-009, FR-019.
type FileRepository struct {
	mu     sync.Mutex
	path   string
	memory *MemoryRepository
}

// OpenFileRepository charge le fichier s'il existe, sinon part d'un journal vide.
// Erreur : fichier illisible ou ligne corrompue. Le démarrage s'arrête alors plutôt
// que de repartir d'un journal tronqué.
func OpenFileRepository(path string) (*FileRepository, error) {
	repo := &FileRepository{path: path, memory: NewMemoryRepository()}
	file, err := os.Open(path) //nolint:gosec // chemin choisi par l'exploitant
	if errors.Is(err, fs.ErrNotExist) {
		return repo, nil
	}
	if err != nil {
		return nil, fmt.Errorf("journal illisible : %w", err)
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		var entry Entry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return nil, fmt.Errorf("journal corrompu, ligne %d : %w", line, err)
		}
		_ = repo.memory.Append(context.Background(), entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("journal illisible : %w", err)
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
	//nolint:gosec // chemin choisi par l'exploitant
	file, err := os.OpenFile(r.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePermissions)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(append(line, '\n'))
	syncErr := file.Sync()
	if err := errors.Join(writeErr, syncErr, file.Close()); err != nil {
		return err
	}
	return r.memory.Append(ctx, entry)
}

// List implémente Repository.
func (r *FileRepository) List(ctx context.Context, merchantID string) ([]Entry, error) {
	return r.memory.List(ctx, merchantID)
}

// Erase implémente Repository : réécrit le fichier sans la commerçante, puis le
// remplace d'un seul geste pour ne jamais laisser un fichier à moitié écrit.
func (r *FileRepository) Erase(ctx context.Context, merchantID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.memory.Erase(ctx, merchantID); err != nil {
		return err
	}
	return r.rewrite(ctx)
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
