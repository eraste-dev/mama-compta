package admin

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sync"
	"time"
)

const auditPermissions = 0o600

// Event est une ligne du journal d'audit (FR-031). Aucun champ ne peut porter une clé,
// un mot de passe ou une phrase de commerçante : le type l'interdit.
type Event struct {
	At     time.Time `json:"at"`
	Actor  string    `json:"actor"`
	Action string    `json:"action"`         // login, logout, test, activate, block, unblock
	Role   string    `json:"role,omitempty"` // la cible : nom validé du fournisseur, du modèle ou de l\'action
	From   string    `json:"from,omitempty"`
	To     string    `json:"to,omitempty"`
	Result string    `json:"result"`           // ok, failed, refused
	Detail string    `json:"detail,omitempty"` // code court, jamais un texte libre
}

// Audit garde les événements en ajout seul, en mémoire et, si un chemin est donné,
// dans un fichier JSON Lines (NFR-010).
type Audit struct {
	mu     sync.Mutex
	path   string
	events []Event
}

// OpenAudit charge le fichier s'il existe. Chemin vide : mémoire seule.
// Erreur : fichier illisible ou corrompu, le démarrage doit alors s'arrêter.
func OpenAudit(path string) (*Audit, error) {
	audit := &Audit{path: path}
	if path == "" {
		return audit, nil
	}
	file, err := os.Open(path) //nolint:gosec // chemin choisi par l'exploitant
	if errors.Is(err, fs.ErrNotExist) {
		return audit, nil
	}
	if err != nil {
		return nil, fmt.Errorf("journal d'audit illisible : %w", err)
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("journal d'audit corrompu, ligne %d : %w", line, err)
		}
		audit.events = append(audit.events, event)
	}
	return audit, scanner.Err()
}

// Record ajoute un événement ; sur disque d'abord, pour qu'aucun changement ne
// passe sans trace. Erreur : écriture impossible.
func (a *Audit) Record(event Event) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.path != "" {
		line, err := json.Marshal(event)
		if err != nil {
			return err
		}
		//nolint:gosec // chemin choisi par l'exploitant
		file, err := os.OpenFile(a.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, auditPermissions)
		if err != nil {
			return err
		}
		_, writeErr := file.Write(append(line, '\n'))
		if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
			return err
		}
	}
	a.events = append(a.events, event)
	return nil
}

// List retourne une copie des événements, du plus ancien au plus récent.
func (a *Audit) List() []Event {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.events)
}
