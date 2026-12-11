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

// Payment dit si une opération est réglée (FR-034). La valeur zéro est « réglée » : c'est
// celle de toutes les lignes écrites avant la v0.3, qui restent lisibles telles quelles.
type Payment int

// États de règlement. Pending : à encaisser pour une vente, à payer pour un achat.
const (
	Paid Payment = iota
	Pending
)

// Draft est une écriture confirmée par la commerçante, pas encore enregistrée.
type Draft struct {
	MerchantID string
	Kind       Kind
	Amount     Amount
	Label      string
	SourceID   string // identifiant du message d'origine, contre les doublons
	Author     string
	// OccurredOn est le jour de l'opération (FR-033, D2). Zéro : le jour de l'enregistrement.
	OccurredOn time.Time
	// Estimated : total approximatif donné de mémoire, toujours dit « environ » (D3).
	Estimated bool
	// Payment : réglée ou à crédit (FR-034, D1). Seules une vente et un achat se règlent plus tard.
	Payment Payment
	// Counterparty : le client ou le fournisseur d'un crédit, facultatif. Donnée personnelle (FR-019).
	Counterparty string
}

// Entry est une ligne du journal. Elle n'est jamais modifiée ni supprimée.
type Entry struct {
	Draft
	ID         string
	RecordedAt time.Time
	Replaces   string // écriture que celle-ci corrige ou annule
	Cancelled  bool   // vrai pour la ligne qui annule
}

// Day retourne le jour de l'opération. Pour une ancienne ligne sans date d'opération,
// c'est le jour de son enregistrement.
func (e Entry) Day() time.Time {
	if e.OccurredOn.IsZero() {
		return dayOf(e.RecordedAt)
	}
	return dayOf(e.OccurredOn)
}

// dayOf ramène un instant au début de son jour, en UTC (heure d'Abidjan).
func dayOf(t time.Time) time.Time {
	year, month, day := t.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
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
	ErrFutureDate   = errors.New("on ne note que ce qui est déjà passé")
	ErrNotActive    = errors.New("écriture introuvable ou déjà remplacée")
)
