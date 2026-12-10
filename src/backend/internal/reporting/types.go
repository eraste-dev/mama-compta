// Package reporting calcule le résultat d'une période (FR-011).
package reporting

import "mamancompta/internal/money"

// Period est la période demandée.
type Period int

// Périodes de FR-011 ; la semaine commence le lundi.
const (
	Day Period = iota + 1
	Week
	Month
)

// Summary est le résultat d'une période. Net = ventes - achats - dépenses professionnelles.
type Summary struct {
	Period  Period
	Net     money.Amount
	HasData bool // faux : ne communiquer aucun montant (NFR-015)
}
