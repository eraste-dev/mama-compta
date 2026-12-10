// Package entries tient le journal de trésorerie en ajout seul (FR-009, FR-021, NFR-010).
package entries

import (
	"errors"
	"time"

	"mamancompta/internal/money"
)

// Amount est le montant d'une écriture, en FCFA entiers.
type Amount = money.Amount

// Kind est la nature d'une écriture.
type Kind int

// Natures prévues au cahier des charges §3.1. La valeur zéro est invalide.
const (
	Sale Kind = iota + 1
	Purchase
	BusinessExpense
	PersonalExpense
	Savings
)

// Draft est une écriture confirmée par la commerçante, pas encore enregistrée.
type Draft struct {
	MerchantID string
	Kind       Kind
	Amount     Amount
	Label      string
	SourceID   string // identifiant du message d'origine, contre les doublons
	Author     string
}

// Entry est une ligne du journal. Elle n'est jamais modifiée ni supprimée.
type Entry struct {
	Draft
	ID         string
	RecordedAt time.Time
	Replaces   string // écriture que celle-ci corrige ou annule
	Cancelled  bool   // vrai pour la ligne qui annule
}

// Change désigne l'écriture à corriger ou annuler et la personne qui le demande.
type Change struct {
	MerchantID string
	EntryID    string
	Author     string
}

// Sources fournit l'heure et les identifiants, injectés pour des tests reproductibles.
type Sources struct {
	Now   func() time.Time
	NewID func() string
}

// Erreurs du journal.
var (
	ErrInvalidDraft = errors.New("écriture invalide")
	ErrNotActive    = errors.New("écriture introuvable ou déjà remplacée")
)
