package conversation

import (
	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

// Answer est le genre de réponse attendu, pour que le canal propose les bons boutons.
type Answer string

// Valeurs d'Answer ; la valeur vide signifie qu'aucune réponse précise n'est attendue.
const (
	AnswerYesNo Answer = "yes_no"
	AnswerScale Answer = "scale" // « mille » ou « francs »
)

// Expectation décrit ce qui est en attente. Kind et Amount sont nuls pour le consentement.
type Expectation struct {
	Answer Answer
	Kind   entries.Kind
	Amount money.Amount
}

// Expectation retourne l'attente en cours d'une commerçante (FR-006).
func (e *Engine) Expectation(merchantID string) Expectation {
	s := e.existing(merchantID)
	if s == nil {
		return Expectation{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.consent == nil && s.consentAsked:
		return Expectation{Answer: AnswerYesNo}
	case s.proposal == nil || e.now().After(s.proposal.pending.ExpiresAt):
		return Expectation{}
	case s.proposal.asksInWords():
		return Expectation{}
	}
	answer := AnswerYesNo
	if s.proposal.needsScale {
		answer = AnswerScale
	}
	return Expectation{Answer: answer, Kind: s.proposal.draft.Kind, Amount: s.proposal.pending.Amount}
}
