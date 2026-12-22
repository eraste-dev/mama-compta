package conversation

import (
	"context"
	"errors"
	"sort"
	"strings"

	"mamancompta/internal/confirmation"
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
		return reply, errors.Join(e.saveConsent(ctx, msg.MerchantID, *s.consent), e.enroll(ctx, msg.MerchantID))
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

// routeText aiguille une phrase qui n'est pas un règlement. Les ordres graves (effacer, annuler) restent aux
// règles, car un modèle ne doit pas pouvoir les déclencher. Pour le reste, le modèle lit la phrase d'abord ;
// les règles ne servent que s'il est absent, en panne ou ne reconnaît rien (ADR-007).
func (e *Engine) routeText(ctx context.Context, s *session, msg Message, text string) (string, error) {
	switch {
	case erasure.MatchString(text) && erasureQuestion.MatchString(text):
		// Répond sans toucher à l'opération en attente : le « oui » suivant lui appartient (FR-019, FR-007).
		return messages.EraseHowTo, nil
	case hesitation.MatchString(text) && (s.proposal == nil || !s.proposal.asksInWords()):
		// Une question en attente (nature, nom…) est reposée par resolve plutôt que remplacée par une attente.
		return messages.Wait, nil
	case ambiguousPaid.MatchString(text):
		return messages.AskPayDirection, nil // on ne devine pas qui a payé (FR-004)
	case erasure.MatchString(text):
		return e.proposeErasure(s, msg.MerchantID), nil
	case cancelLast.MatchString(text):
		return e.proposeCancel(ctx, s, msg.MerchantID)
	case isOutflow(text):
		// Achat, dépense du commerce ou dépense perso changent le gain : on ne devine pas (FR-004).
		// Si la phrase dit déjà la nature (« l'électricité du commerce »), on ne la redemande pas.
		if kind, said := natureIn(text); said {
			return e.propose(ctx, s, msg, heard{kind: kind, askAmount: true, natureKnown: true})
		}
		return e.askNature(s, msg, draftFor(msg.MerchantID)), nil
	case s.proposal != nil && !startsNewRequest(text):
		return e.resolve(ctx, s, msg)
	}
	if reply, handled, err := e.modelFirst(ctx, s, msg, text); handled || err != nil {
		return reply, err
	}
	return e.routeRules(ctx, s, msg, text)
}

// startsNewRequest dit si la phrase est une nouvelle demande plutôt qu'une réponse à la question en cours.
// « oui », « non » et les réponses sans mot d'opération restent des réponses ; une nouvelle demande l'emporte
// pour qu'une autre opération ne passe jamais pour une correction. Seules les règles en jugent ici : pas
// d'appel au modèle pour un « oui ».
func startsNewRequest(text string) bool {
	if confirmation.Answer(text) != confirmation.Awaiting {
		return false
	}
	return operationKind(text) != 0 || resultWords.MatchString(text) || balance.MatchString(text) || reportWords.MatchString(text) ||
		owedQuery.MatchString(text) || asksJournal(text) || madeAnAmount(text)
}

// routeRules est le secours sans modèle : les mots-clés reconnaissent ce qu'ils savent, le reste fait répéter.
func (e *Engine) routeRules(ctx context.Context, s *session, msg Message, text string) (string, error) {
	if reply, handled, err := e.routeQuestion(ctx, msg.MerchantID, text); handled || err != nil {
		return reply, err
	}
	switch {
	case madeAnAmount(text):
		return e.askShape(s, msg), nil
	case operationKind(text) != 0:
		return e.propose(ctx, s, msg, heard{kind: operationKind(text), label: labelOf(text), askAmount: true})
	case s.proposal != nil:
		return e.resolve(ctx, s, msg)
	case greeting.MatchString(text):
		return messages.Greeting, nil
	}
	return messages.Repeat, nil
}

// routeQuestion répond aux questions de chiffres : résultat, bilan, ce qui est dû. Elles
// n'écrivent rien. handled est faux quand la phrase n'en est pas une.
func (e *Engine) routeQuestion(
	ctx context.Context, merchantID, text string,
) (reply string, handled bool, err error) {
	var answer func() (string, error)
	switch {
	case reportWords.MatchString(text):
		answer = func() (string, error) { return e.report(ctx, merchantID, reportPeriodOf(text)) }
	case balance.MatchString(text) && shortPeriod.MatchString(text):
		// « le bilan de la semaine » : la période dite est respectée, jamais remplacée par le mois.
		answer = func() (string, error) { return e.result(ctx, merchantID, periodOf(text)) }
	case balance.MatchString(text):
		answer = func() (string, error) { return e.balance(ctx, merchantID) }
	case owedQuery.MatchString(text):
		answer = func() (string, error) { return e.owedNow(ctx, merchantID) }
	case asksJournal(text):
		answer = func() (string, error) { return e.lastNoted(ctx, merchantID) }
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

// lastNotedCount borne la liste dite à voix haute : au-delà, elle ne se retient pas.
const lastNotedCount = 3

// asksJournal : question sur ce qui est déjà noté. Une phrase qui dit un montant (« j'ai déjà noté 5 000 ») est
// une opération, pas une question.
func asksJournal(text string) bool { return journalQuery.MatchString(text) && !saysAnAmount(text) }

// lastNoted dit les dernières opérations du journal, depuis le journal lui-même (FR-009).
func (e *Engine) lastNoted(ctx context.Context, merchantID string) (string, error) {
	active, err := e.journal.Active(ctx, merchantID)
	if err != nil {
		return "", err
	}
	sort.SliceStable(active, func(i, j int) bool { return active[i].RecordedAt.After(active[j].RecordedAt) })
	if len(active) > lastNotedCount {
		active = active[:lastNotedCount]
	}
	return messages.LastEntries(active), nil
}

// balance formule le bilan du mois à la demande (FR-012).
func (e *Engine) balance(ctx context.Context, merchantID string) (string, error) {
	books, err := e.Books(ctx, merchantID)
	if err != nil {
		return "", err
	}
	return messages.Balance(reporting.MonthlyBalance(books, e.now())), nil
}

// report dit le rapport d'activité à voix haute, en peu de phrases (FR-040, FR-010).
func (e *Engine) report(ctx context.Context, merchantID string, period reporting.Period) (string, error) {
	books, err := e.Books(ctx, merchantID)
	if err != nil {
		return "", err
	}
	return messages.ReportSpoken(reporting.BuildReport(books, period, e.now())), nil
}

// reportPeriodOf lit la période du rapport : la semaine si elle est dite, sinon le mois.
func reportPeriodOf(text string) reporting.Period {
	if strings.Contains(text, "semaine") {
		return reporting.Week
	}
	return reporting.Month
}
