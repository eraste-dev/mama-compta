package entries

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// settlementsSuffix : les règlements vivent dans un second fichier voisin du journal, au même
// format JSON Lines, pour que les anciennes lignes du journal restent lisibles telles quelles.
const settlementsSuffix = ".settlements"

// readLines lit un fichier JSON Lines et passe chaque ligne à decode. Un fichier absent n'est
// pas une erreur. Erreur : fichier illisible ou ligne corrompue (le démarrage doit s'arrêter).
func readLines(path string, decode func(line []byte) error) error {
	file, err := os.Open(path) //nolint:gosec // chemin choisi par l'exploitant
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("journal illisible : %w", err)
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		if err := decode(scanner.Bytes()); err != nil {
			return fmt.Errorf("journal corrompu, ligne %d de %s : %w", line, path, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("journal illisible : %w", err)
	}
	return nil
}

// appendLine ajoute une ligne à la fin d'un fichier et force l'écriture sur le disque.
func appendLine(path string, line []byte) error {
	//nolint:gosec // chemin choisi par l'exploitant
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePermissions)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(append(line, '\n'))
	syncErr := file.Sync()
	return errors.Join(writeErr, syncErr, file.Close())
}

// loadSettlements charge le fichier des règlements dans la mémoire.
func (r *FileRepository) loadSettlements() error {
	return readLines(r.settlementsPath, func(line []byte) error {
		var settlement Settlement
		if err := json.Unmarshal(line, &settlement); err != nil {
			return err
		}
		return r.memory.AppendSettlement(context.Background(), settlement)
	})
}

// AppendSettlement implémente Repository : écrit sur le disque avant de garder en mémoire.
func (r *FileRepository) AppendSettlement(ctx context.Context, settlement Settlement) error {
	line, err := json.Marshal(settlement)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := appendLine(r.settlementsPath, line); err != nil {
		return err
	}
	return r.memory.AppendSettlement(ctx, settlement)
}

// ListSettlements implémente Repository.
func (r *FileRepository) ListSettlements(ctx context.Context, merchantID string) ([]Settlement, error) {
	return r.memory.ListSettlements(ctx, merchantID)
}

// rewriteSettlements réécrit le fichier des règlements sans ceux d'une commerçante effacée,
// puis le remplace d'un seul geste.
func (r *FileRepository) rewriteSettlements() error {
	r.memory.mu.RLock()
	defer r.memory.mu.RUnlock()
	temp := r.settlementsPath + ".tmp"
	//nolint:gosec // chemin choisi par l'exploitant
	file, err := os.OpenFile(temp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, filePermissions)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	var encodeErr error
	for _, settlement := range r.memory.settlements {
		if encodeErr = encoder.Encode(settlement); encodeErr != nil {
			break
		}
	}
	if err := errors.Join(encodeErr, file.Sync(), file.Close()); err != nil {
		_ = os.Remove(temp)
		return err
	}
	return os.Rename(temp, r.settlementsPath)
}
