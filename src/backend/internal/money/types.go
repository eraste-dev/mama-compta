// Package money représente les montants en FCFA et les lit dans une phrase dite (FR-005).
package money

import "errors"

// Amount est un montant en francs CFA entiers. Jamais de flottant (règle projet).
type Amount int64

// Max borne un montant plausible pour une commerçante ; au-delà, on fait répéter.
const Max Amount = 100_000_000

// Erreurs de lecture d'un montant. Aucune n'autorise à deviner une valeur.
var (
	ErrNoAmount       = errors.New("aucun montant")
	ErrAmbiguous      = errors.New("montant ambigu")
	ErrSeveralAmounts = errors.New("plusieurs montants")
	ErrUnsupported    = errors.New("forme de montant non prise en charge")
	ErrOutOfRange     = errors.New("montant hors limites")
)

// number est un nombre repéré dans une phrase.
type number struct {
	value      Amount
	hasUnit    bool // suivi de « francs » : plus d'ambiguïté sur l'échelle
	isArticle  bool // « un » ou « une » seul, qui n'est pas un montant
	isAdjacent bool // collé au précédent (« deux trois mille ») : on ne tranche pas
}
