package entries

import (
	"errors"
	"time"
)

// Settlement est un règlement d'une vente ou d'un achat à crédit (FR-034, D1) : une nouvelle
// ligne liée à l'opération d'origine, jamais une modification de celle-ci (NFR-010).
// L'annulation d'un règlement est elle aussi une nouvelle ligne (Cancelled, Replaces).
type Settlement struct {
	ID         string
	MerchantID string
	EntryID    string // l'opération à crédit réglée
	Amount     Amount
	// OccurredOn est le jour où l'argent a changé de main (FR-033, D2) ; il compte dans le gain.
	OccurredOn time.Time
	RecordedAt time.Time
	Author     string
	SourceID   string // identifiant du message d'origine, contre les doublons
	Replaces   string // règlement que cette ligne annule
	Cancelled  bool   // vrai pour la ligne qui annule
}

// Day retourne le jour du règlement ; pour une ligne sans date, son jour d'enregistrement.
func (s Settlement) Day() time.Time {
	if s.OccurredOn.IsZero() {
		return dayOf(s.RecordedAt)
	}
	return dayOf(s.OccurredOn)
}

// SettleRequest demande de régler tout ou partie d'une opération à crédit.
type SettleRequest struct {
	MerchantID string
	EntryID    string
	Amount     Amount
	OccurredOn time.Time // zéro : aujourd'hui
	SourceID   string
	Author     string
}

// SettlementChange désigne le règlement à annuler et la personne qui le demande.
type SettlementChange struct {
	MerchantID   string
	SettlementID string
	Author       string
}

// Erreurs propres aux règlements.
var (
	ErrNotPending       = errors.New("cette opération n'est pas à crédit")
	ErrExceedsRemaining = errors.New("le règlement dépasse ce qui reste")
	ErrHasSettlements   = errors.New("des règlements existent : défaire d'abord le règlement")
)
