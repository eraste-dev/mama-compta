package conversation

import (
	"context"

	"mamancompta/internal/messages"
	"mamancompta/internal/reporting"
)

// route aiguille un message : une nouvelle demande l'emporte sur la réponse attendue,
// pour qu'une autre opération ne passe jamais pour une correction.
func (e *Engine) route(ctx context.Context, s *session, msg Message) (string, error) {
	if s.consent == nil {
		return e.askConsent(s, msg), nil
	}
	text := normalize(msg.Text)
	switch {
	case erasure.MatchString(text):
		return e.proposeErasure(s, msg.MerchantID), nil
	case balance.MatchString(text):
		return e.balance(ctx, msg.MerchantID)
	case resultWords.MatchString(text):
		return e.result(ctx, msg.MerchantID, periodOf(text))
	case cancelLast.MatchString(text):
		return e.proposeCancel(ctx, s, msg.MerchantID)
	case operationKind(text) != 0:
		return e.propose(s, msg, heard{kind: operationKind(text), label: labelOf(text), askAmount: true}), nil
	case s.proposal != nil:
		return e.resolve(ctx, s, msg)
	case greeting.MatchString(text):
		return messages.Greeting, nil
	}
	return e.interpret(ctx, s, msg)
}

// result calcule et formule le résultat (FR-011).
func (e *Engine) result(ctx context.Context, merchantID string, period reporting.Period) (string, error) {
	active, err := e.journal.Active(ctx, merchantID)
	if err != nil {
		return "", err
	}
	return messages.Result(reporting.Summarize(active, period, e.now())), nil
}

// balance formule le bilan du mois à la demande (FR-012).
func (e *Engine) balance(ctx context.Context, merchantID string) (string, error) {
	active, err := e.journal.Active(ctx, merchantID)
	if err != nil {
		return "", err
	}
	return messages.Balance(reporting.MonthlyBalance(active, e.now())), nil
}
