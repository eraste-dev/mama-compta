// Package account gère le compte facultatif d'une commerçante (FR-037, FR-038) : un numéro de
// téléphone et un mot de passe rattachés à son identifiant aléatoire déjà délivré (ADR-006).
//
// Le compte sert à retrouver ses données depuis un autre appareil. Le numéro n'est jamais stocké
// en clair (chiffré + empreinte à clé secrète) et le mot de passe seulement sous forme d'empreinte lente.
package account

import (
	"context"
	"errors"
	"time"
)

// Refus du service. L'interface les traduit en codes courts ; aucun ne contient de donnée personnelle.
var (
	ErrInvalidPhone    = errors.New("numéro invalide")
	ErrWeakPassword    = errors.New("mot de passe trop faible")
	ErrTaken           = errors.New("numéro déjà utilisé")
	ErrHasAccount      = errors.New("cette commerçante a déjà un compte")
	ErrBadCredentials  = errors.New("numéro ou mot de passe incorrect")
	ErrLocked          = errors.New("trop d'essais")
	ErrBlocked         = errors.New("compte bloqué")
	ErrNotFound        = errors.New("compte introuvable")
	ErrSecretTooShort  = errors.New("secret des comptes trop court")
	ErrUnreadableValue = errors.New("valeur chiffrée illisible")
)

// Record est un compte tel que conservé : rien de lisible sur la personne.
type Record struct {
	MerchantID   string
	PhoneCipher  []byte // numéro chiffré (AES-GCM) : relu seulement pour l'afficher masqué ou écrire sur WhatsApp
	PhoneHash    string // empreinte à clé secrète : sert à retrouver le compte à la connexion
	PasswordHash string // empreinte lente (bcrypt) du mot de passe poivré
	Blocked      bool
	CreatedAt    time.Time
}

// View est ce que le back-office voit d'un compte : un numéro masqué et une référence opaque.
// La référence n'est pas l'identifiant de la commerçante, qui donne accès à ses données.
type View struct {
	Ref       string
	PhoneHint string
	CreatedAt time.Time
	Blocked   bool
}

// Registration demande la création d'un compte pour une commerçante qui existe déjà.
type Registration struct {
	MerchantID string
	Phone      string
	Password   string
	Source     string // adresse de l'appelant : sert seulement à limiter les essais
}

// Credentials est une demande de connexion.
type Credentials struct {
	Phone    string
	Password string
	Source   string
}

// Repository conserve les comptes et les essais de connexion.
//
// Pattern : Repository (port côté domaine) ; adaptateurs : sqlstore et accounttest.
type Repository interface {
	// Create enregistre un compte. ErrTaken si le numéro sert déjà, ErrHasAccount si la commerçante a déjà un compte.
	Create(ctx context.Context, record Record) error
	// ByPhone retrouve un compte par l'empreinte du numéro. ErrNotFound si aucun.
	ByPhone(ctx context.Context, phoneHash string) (Record, error)
	// List retourne tous les comptes, du plus ancien au plus récent.
	List(ctx context.Context) ([]Record, error)
	// SetBlocked bloque ou débloque. ErrNotFound si la commerçante n'a pas de compte.
	SetBlocked(ctx context.Context, merchantID string, blocked bool) error
	// AddAttempt note un essai (clé = empreinte, jamais le numéro ni l'adresse en clair).
	AddAttempt(ctx context.Context, key string, at time.Time) error
	// CountAttempts compte les essais d'une clé depuis la date donnée.
	CountAttempts(ctx context.Context, key string, since time.Time) (int, error)
}

// Audit journalise les actions de l'administrateur sur les comptes, sans numéro (FR-031, FR-038).
type Audit interface {
	Note(actor, action string) error
}
