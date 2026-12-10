package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// loadChoices lit les choix conservés (rôle → nom). Fichier absent : aucun choix.
func loadChoices(path string) (map[string]string, error) {
	choices := map[string]string{}
	if path == "" {
		return choices, nil
	}
	data, err := os.ReadFile(path) //nolint:gosec // chemin choisi par l'exploitant
	if errors.Is(err, fs.ErrNotExist) {
		return choices, nil
	}
	if err != nil {
		return nil, fmt.Errorf("réglages illisibles : %w", err)
	}
	if err := json.Unmarshal(data, &choices); err != nil {
		return nil, fmt.Errorf("réglages corrompus : %w", err)
	}
	return choices, nil
}

// saveChoices remplace le fichier d'un seul geste, lisible par le seul propriétaire.
func saveChoices(path string, choices map[string]string) error {
	if path == "" {
		return nil
	}
	data, err := json.Marshal(choices)
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, auditPermissions); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
