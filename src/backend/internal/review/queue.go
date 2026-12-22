package review

import (
	"context"
	"strings"
	"sync"
)

// Queue est la file de revue : état en mémoire, historique en ajout seul sur disque.
// Convient à un seul processus (démonstration) ; le pilote passera à une base derrière
// la même interface (ADR-005).
//
// Pattern : Repository + journal d'événements en ajout seul (FR-016, FR-021).
type Queue struct {
	mu      sync.Mutex
	path    string
	sources Sources
	items   map[string]*Item
	order   []string // ordre d'arrivée
}

// Open charge la file depuis le fichier (chemin vide : mémoire seule).
// Erreur : fichier illisible ou corrompu ; le démarrage doit alors s'arrêter.
func Open(path string, sources Sources) (*Queue, error) {
	q := &Queue{path: path, sources: sources, items: map[string]*Item{}}
	events, err := readEvents(path)
	if err != nil {
		return nil, err
	}
	for _, e := range events {
		q.apply(e)
	}
	return q, nil
}

// apply fait avancer l'état d'un événement ; sert au chargement et à chaque ajout.
func (q *Queue) apply(e event) {
	switch e.Type {
	case "queued":
		q.items[e.ID] = &Item{ID: e.ID, MerchantID: e.MerchantID, Text: e.Text, Reason: e.Reason,
			Status: Pending, QueuedAt: e.At}
		q.order = append(q.order, e.ID)
	case "done", "rejected":
		if item := q.items[e.ID]; item != nil {
			item.Status = Done
			if e.Type == "rejected" {
				item.Status = Rejected
			}
			item.ReviewedBy, item.ReviewedAt, item.Before, item.After = e.By, e.At, e.Before, e.After
		}
	}
}

// Submit met un vocal en attente. Erreurs : ErrInvalidText, ErrQueueFull, écriture.
func (q *Queue) Submit(_ context.Context, s Submission) (Item, error) {
	text := strings.TrimSpace(s.Text)
	if text == "" || len([]rune(text)) > maxText {
		return Item{}, ErrInvalidText
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.pendingCount() >= maxPending {
		return Item{}, ErrQueueFull
	}
	e := event{Type: "queued", ID: q.sources.NewID(), At: q.sources.Now(),
		MerchantID: s.MerchantID, Text: text, Reason: s.Reason}
	if err := appendEvent(q.path, e); err != nil {
		return Item{}, err
	}
	q.apply(e)
	return *q.items[e.ID], nil
}

func (q *Queue) pendingCount() int {
	count := 0
	for _, item := range q.items {
		if item.Status == Pending {
			count++
		}
	}
	return count
}

// Pending retourne les vocaux à vérifier, du plus ancien au plus récent.
func (q *Queue) Pending() []Item {
	q.mu.Lock()
	defer q.mu.Unlock()
	pending := []Item{}
	for _, id := range q.order {
		if item := q.items[id]; item.Status == Pending {
			pending = append(pending, *item)
		}
	}
	return pending
}

// Find retourne un élément quel que soit son état.
func (q *Queue) Find(id string) (Item, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if item := q.items[id]; item != nil {
		return *item, true
	}
	return Item{}, false
}

// Resolve enregistre le texte corrigé par le coach. Elle ne crée aucune écriture
// comptable : la commerçante confirmera elle-même (FR-007).
// Erreurs : ErrNotFound, ErrAlreadyDone, ErrInvalidText, écriture.
func (q *Queue) Resolve(_ context.Context, id, corrected, actor string) error {
	corrected = strings.TrimSpace(corrected)
	if corrected == "" || len([]rune(corrected)) > maxText {
		return ErrInvalidText
	}
	return q.decide(id, event{Type: "done", By: actor, After: corrected})
}

// Reject écarte un vocal inutilisable. Erreurs : ErrNotFound, ErrAlreadyDone, écriture.
func (q *Queue) Reject(_ context.Context, id, actor string) error {
	return q.decide(id, event{Type: "rejected", By: actor})
}

func (q *Queue) decide(id string, e event) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	item := q.items[id]
	if item == nil {
		return ErrNotFound
	}
	if item.Status != Pending {
		return ErrAlreadyDone
	}
	e.ID, e.At, e.Before = id, q.sources.Now(), item.Text
	if err := appendEvent(q.path, e); err != nil {
		return err
	}
	q.apply(e)
	return nil
}
