package review

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

const filePermissions = 0o600 // lisible par le seul propriétaire

// event est une ligne du fichier : la file est une suite d'événements en ajout seul,
// jamais réécrits (une correction est un nouvel événement, pas une modification).
type event struct {
	Type       string    `json:"type"` // queued, done, rejected
	ID         string    `json:"id"`
	At         time.Time `json:"at"`
	MerchantID string    `json:"merchantId,omitempty"`
	Text       string    `json:"text,omitempty"`
	Reason     Reason    `json:"reason,omitempty"`
	By         string    `json:"by,omitempty"`
	Before     string    `json:"before,omitempty"`
	After      string    `json:"after,omitempty"`
}

// appendEvent écrit une ligne et force l'écriture sur le disque. Chemin vide : rien.
func appendEvent(path string, e event) error {
	if path == "" {
		return nil
	}
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	//nolint:gosec // chemin choisi par l'exploitant
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePermissions)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(append(line, '\n'))
	return errors.Join(writeErr, file.Sync(), file.Close())
}

// readEvents relit le fichier. Fichier absent : file vide. Ligne corrompue : erreur,
// car repartir d'une file tronquée ferait perdre des vocaux sans le dire.
func readEvents(path string) ([]event, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path) //nolint:gosec // chemin choisi par l'exploitant
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("file de revue illisible : %w", err)
	}
	defer func() { _ = file.Close() }()
	var events []event
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		var e event
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("file de revue corrompue, ligne %d : %w", line, err)
		}
		events = append(events, e)
	}
	return events, scanner.Err()
}
