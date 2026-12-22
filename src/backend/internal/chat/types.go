// Package chat conserve et gère les conversations d'une commerçante : liste, reprise, renommer, épingler,
// supprimer (FR-039). Les conversations sont du texte, séparées du journal comptable : en supprimer une
// n'efface aucune écriture (FR-007).
package chat

import (
	"context"
	"errors"
	"time"
)

// Limites : bornent le stockage et le texte accepté.
const (
	Retention    = 90 * 24 * time.Hour // durée de conservation du dernier échange (FR-039)
	MaxTitle     = 60                  // caractères d'un titre
	AutoTitle    = 40                  // caractères du titre tiré de la première phrase
	MaxLines     = 500                 // échanges par conversation
	MaxPerMerch  = 200                 // conversations par commerçante ; au-delà, la plus ancienne non épinglée part
	AuthorMerch  = "merchant"
	AuthorSystem = "assistant"
)

var (
	ErrNotFound     = errors.New("conversation introuvable")
	ErrInvalidID    = errors.New("identifiant de conversation invalide")
	ErrInvalidTitle = errors.New("titre invalide")
	ErrFull         = errors.New("conversation pleine")
)

// Chat est une conversation dans la liste.
type Chat struct {
	ID        string
	Title     string
	Pinned    bool
	UpdatedAt time.Time
}

// Line est un échange : ce que la commerçante a dit ou ce que l'assistant a répondu.
type Line struct {
	Author string
	Text   string
	At     time.Time
}

// Repository est le port de stockage (pattern Repository). Toutes les méthodes sont bornées par la
// commerçante : un identifiant de conversation d'une autre commerçante est « introuvable ».
type Repository interface {
	// AddUserLine ajoute un échange et crée la conversation (avec ce titre) si elle n'existe pas.
	AddUserLine(ctx context.Context, merchantID, chatID, title string, line Line) error
	// AddReply ajoute la réponse ; ErrNotFound si la conversation a disparu (par ex. après un effacement).
	AddReply(ctx context.Context, merchantID, chatID string, line Line) error
	List(ctx context.Context, merchantID string, since time.Time) ([]Chat, error)
	Lines(ctx context.Context, merchantID, chatID string, since time.Time) ([]Line, error)
	// Recent rend au plus limit derniers échanges, dans l'ordre : la lecture ne coûte pas plus cher
	// quand la conversation s'allonge.
	Recent(ctx context.Context, merchantID, chatID string, since time.Time, limit int) ([]Line, error)
	Rename(ctx context.Context, merchantID, chatID, title string) error
	Pin(ctx context.Context, merchantID, chatID string, pinned bool) error
	Delete(ctx context.Context, merchantID, chatID string) error
	// Purge supprime les conversations dont le dernier échange est plus ancien que before.
	Purge(ctx context.Context, before time.Time) error
}
