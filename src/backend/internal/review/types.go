// Package review tient la file de revue humaine des vocaux mal compris (FR-016) et la
// trace des décisions du coach (FR-021). Elle ne garde que du texte : jamais d'audio
// (NFR-006), et elle ne crée aucune écriture comptable (FR-007).
package review

import (
	"errors"
	"time"
)

// Reason dit pourquoi un vocal part en revue.
type Reason string

// Motifs d'envoi en revue.
const (
	LowConfidence Reason = "low_confidence" // la transcription doute d'elle-même
	UnclearTwice  Reason = "unclear_twice"  // deux « répétez » de suite
)

// Status est l'état d'un vocal dans la file.
type Status string

// États d'un élément de la file.
const (
	Pending  Status = "pending"
	Done     Status = "done"
	Rejected Status = "rejected"
)

const (
	maxText    = 500 // comme un message ordinaire
	maxPending = 200 // borne la mémoire : au-delà, la file refuse (ErrQueueFull)
)

// Erreurs de la file.
var (
	ErrNotFound    = errors.New("vocal introuvable")
	ErrAlreadyDone = errors.New("vocal déjà traité")
	ErrInvalidText = errors.New("texte vide ou trop long")
	ErrQueueFull   = errors.New("file de revue pleine")
)

// Submission est ce que la conversation envoie en revue.
type Submission struct {
	MerchantID string // identifiant opaque, jamais un numéro ni un nom
	Text       string // le texte entendu
	Reason     Reason
}

// Item est un vocal en revue, avec la trace de la décision (FR-021).
type Item struct {
	ID         string    `json:"id"`
	MerchantID string    `json:"-"` // gardé pour répondre plus tard, jamais montré au coach
	Text       string    `json:"text"`
	Reason     Reason    `json:"reason"`
	Status     Status    `json:"status"`
	QueuedAt   time.Time `json:"queuedAt"`
	ReviewedBy string    `json:"reviewedBy,omitempty"`
	ReviewedAt time.Time `json:"reviewedAt,omitzero"`
	Before     string    `json:"before,omitempty"` // texte entendu, avant correction
	After      string    `json:"after,omitempty"`  // texte corrigé par le coach
}

// Sources isole l'horloge et les identifiants pour les tests.
type Sources struct {
	Now   func() time.Time
	NewID func() string
}
