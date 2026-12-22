// Package activity garde la trace de chaque appel à un modèle d'IA (FR-044) : qui a répondu, en combien de temps,
// avec quel résultat. Des métadonnées seulement : le type Event n'a aucun champ pour une phrase, une réponse
// du modèle, une clé ou un identifiant de commerçante, donc aucun appelant ne peut en écrire.
package activity

import (
	"context"
	"time"
)

// Action est ce que l'application demandait au modèle.
type Action string

// Les actions tracées, les mêmes que celles du back-office (FR-043).
const (
	Understanding Action = "understanding"
	Chat          Action = "chat"
	Help          Action = "help"
	Transcription Action = "transcription"
	// Test : un test lancé depuis le back-office (phrase ou son fictifs, FR-030), hors de toute conversation.
	Test Action = "test"
)

// Result est l'issue d'un appel.
type Result string

// Les résultats. Canceled n'est pas une panne : la commerçante a quitté avant la réponse.
const (
	OK        Result = "ok"
	Failed    Result = "failed"
	Timeout   Result = "timeout"
	BadFormat Result = "bad_format"
	Canceled  Result = "canceled"
)

// Event est la trace d'un appel à un modèle. Rank vaut 0 pour le premier de la liste : un appel réussi au rang 1
// ou plus est un relais, car ceux qui le précèdent ont échoué.
type Event struct {
	At         time.Time `json:"at"`
	Action     Action    `json:"action"`
	Provider   string    `json:"provider"`
	Model      string    `json:"model"`
	Rank       int       `json:"rank"`
	DurationMs int64     `json:"durationMs"`
	Result     Result    `json:"result"`
	// Intent : l'intention lue, pour une compréhension réussie seulement (code court, jamais du texte libre).
	Intent string `json:"intent,omitempty"`
}

// Filter restreint une lecture ; une valeur vide ne filtre pas.
type Filter struct {
	Action   Action
	Provider string
	Result   Result
	Limit    int
}

const (
	// Retention : au-delà, les traces sont purgées (FR-044).
	Retention = 30 * 24 * time.Hour
	// MaxList borne une lecture pour l'écran.
	MaxList = 500
)

// Repository est le port de stockage (pattern Repository).
type Repository interface {
	// Append ajoute des traces ; elles ne se modifient jamais.
	Append(ctx context.Context, events []Event) error
	// List rend les traces du filtre, les plus récentes d'abord.
	List(ctx context.Context, filter Filter) ([]Event, error)
	// Purge supprime les traces plus anciennes que before.
	Purge(ctx context.Context, before time.Time) error
	// Clear supprime toutes les traces (bouton « Vider » du back-office).
	Clear(ctx context.Context) error
}
