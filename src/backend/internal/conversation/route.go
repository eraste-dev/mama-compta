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
		reply := e.askConsent(s, msg)
		if s.consent == nil {
			return reply, nil
		}
		return reply, e.enroll(ctx, msg.MerchantID)
	}
	text := normalize(msg.Text)
	// « une seule vente » répond à la question : cela ne doit pas passer pour une nouvelle opération.
	if s.proposal != nil && s.proposal.needsShape {
		return e.resolve(ctx, s, msg)
	}
	if reply, handled, err := e.trySettlement(ctx, s, msg, text); handled || err != nil {
		return reply, err
	}
	if reply, handled, err := e.routeDigest(ctx, s, msg, text); handled || err != nil {
		return reply, err
	}
	return e.routeText(ctx, s, msg, text)
}

// routeText aiguille une phrase qui n'est pas un règlement.
func (e *Engine) routeText(ctx context.Context, s *session, msg Message, text string) (string, error) {
	if reply, handled, err := e.routeQuestion(ctx, msg.MerchantID, text); handled || err != nil {
		return reply, err
	}
	switch {
	case erasure.MatchString(text):
		return e.proposeErasure(s, msg.MerchantID), nil
	case cancelLast.MatchString(text):
		return e.proposeCancel(ctx, s, msg.MerchantID)
	case madeAnAmount(text):
		return e.askShape(s, msg), nil
	case operationKind(text) != 0:
		return e.propose(ctx, s, msg, heard{kind: operationKind(text), label: labelOf(text), askAmount: true})
	case s.proposal != nil:
		return e.resolve(ctx, s, msg)
	case greeting.MatchString(text):
		return messages.Greeting, nil
	}
	return e.interpret(ctx, s, msg)
}

// routeQuestion répond aux questions de chiffres : résultat, bilan, ce qui est dû. Elles
// n'écrivent rien. handled est faux quand la phrase n'en est pas une.
func (e *Engine) routeQuestion(
	ctx context.Context, merchantID, text string,
) (reply string, handled bool, err error) {
	var answer func() (string, error)
	switch {
	case balance.MatchString(text) && shortPeriod.MatchString(text):
		// « le bilan de la semaine » : la période dite est respectée, jamais remplacée par le mois.
		answer = func() (string, error) { return e.result(ctx, merchantID, periodOf(text)) }
	case balance.MatchString(text):
		answer = func() (string, error) { return e.balance(ctx, merchantID) }
	case owedQuery.MatchString(text):
		answer = func() (string, error) { return e.owedNow(ctx, merchantID) }
	case resultWords.MatchString(text):
		answer = func() (string, error) { return e.result(ctx, merchantID, periodOf(text)) }
	default:
		return "", false, nil
	}
	reply, err = answer()
	return reply, true, err
}

// Books retourne les écritures et règlements en vigueur d'une commerçante, prêts à calculer.
func (e *Engine) Books(ctx context.Context, merchantID string) (reporting.Books, error) {
	active, err := e.journal.Active(ctx, merchantID)
	if err != nil {
		return reporting.Books{}, err
	}
	settlements, err := e.journal.Settlements(ctx, merchantID)
	if err != nil {
		return reporting.Books{}, err
	}
	return reporting.Books{Entries: active, Settlements: settlements}, nil
}

// result calcule et formule le résultat (FR-011).
func (e *Engine) result(ctx context.Context, merchantID string, period reporting.Period) (string, error) {
	books, err := e.Books(ctx, merchantID)
	if err != nil {
		return "", err
	}
	return messages.Result(reporting.Summarize(books, period, e.now())), nil
}

// owedNow dit ce qui reste à encaisser et à payer, sans rien écrire (FR-034).
func (e *Engine) owedNow(ctx context.Context, merchantID string) (string, error) {
	books, err := e.Books(ctx, merchantID)
	if err != nil {
		return "", err
	}
	summary := reporting.Summarize(books, reporting.Day, e.now())
	return messages.Owed(summary.ToCollect, summary.ToPay), nil
}

// balance formule le bilan du mois à la demande (FR-012).
func (e *Engine) balance(ctx context.Context, merchantID string) (string, error) {
	books, err := e.Books(ctx, merchantID)
	if err != nil {
		return "", err
	}
	return messages.Balance(reporting.MonthlyBalance(books, e.now())), nil
}
