// Package confirmation fait confirmer une écriture avant tout enregistrement (FR-006, FR-007).
//
// Pattern : State (machine à états immuable).
package confirmation

import (
	"time"

	"mamancompta/internal/money"
)

// State est l'étape d'une demande de confirmation.
type State int

// Seul Confirmed autorise une écriture ; Awaiting est le seul état qui évolue.
const (
	Awaiting State = iota + 1
	Confirmed
	Cancelled
	Expired
)

// Pending est une écriture proposée, en attente de la réponse de la commerçante.
type Pending struct {
	State     State
	Amount    money.Amount
	ExpiresAt time.Time
}
