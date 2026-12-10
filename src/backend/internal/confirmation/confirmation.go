package confirmation

import (
	"errors"
	"strings"
	"time"
	"unicode"

	"mamancompta/internal/money"
)

// Listes fermées : toute autre tournure fait redemander plutôt que risquer une écriture.
var (
	yesWords    = map[string]bool{"oui": true, "ouais": true, "d'accord": true, "exactement": true}
	noWords     = map[string]bool{"non": true, "annule": true, "annulez": true, "annuler": true}
	fillerWords = map[string]bool{"c'est": true, "ça": true, "bon": true, "merci": true,
		"je": true, "suis": true}
)

// New ouvre une demande de confirmation valable jusqu'à expiresAt.
func New(amount money.Amount, expiresAt time.Time) Pending {
	return Pending{State: Awaiting, Amount: amount, ExpiresAt: expiresAt}
}

// Reply applique la réponse reçue à l'instant now et retourne une nouvelle valeur (FR-008).
// Un montant dans la réponse est une correction : il faudra reconfirmer.
func (p Pending) Reply(text string, now time.Time) Pending {
	if p.State != Awaiting {
		return p
	}
	if now.After(p.ExpiresAt) {
		p.State = Expired
		return p
	}
	amount, err := money.Parse(text)
	if err == nil {
		p.Amount = amount
		return p
	}
	if errors.Is(err, money.ErrNoAmount) {
		p.State = Answer(text)
	}
	return p
}

// Answer classe un « oui » ou un « non » ; Awaiting signifie « pas compris ».
func Answer(text string) State {
	words := strings.FieldsFunc(strings.ToLower(strings.ReplaceAll(text, "’", "'")), isSeparator)
	var yes, no int
	for _, word := range words {
		switch {
		case yesWords[word]:
			yes++
		case noWords[word]:
			no++
		case !fillerWords[word]:
			return Awaiting
		}
	}
	switch {
	case yes > 0 && no == 0:
		return Confirmed
	case no > 0 && yes == 0:
		return Cancelled
	}
	return Awaiting
}

func isSeparator(r rune) bool { return !unicode.IsLetter(r) && r != '\'' }
