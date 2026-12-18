package conversation

import (
	"context"
	"log/slog"
	"strings"

	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/reporting"
	"mamancompta/internal/understanding"
)

var (
	modelKinds = map[understanding.Intent]entries.Kind{
		understanding.Sale:            entries.Sale,
		understanding.Purchase:        entries.Purchase,
		understanding.BusinessExpense: entries.BusinessExpense,
		understanding.PersonalExpense: entries.PersonalExpense,
	}
	modelPeriods = map[understanding.Intent]reporting.Period{
		understanding.ResultDay:   reporting.Day,
		understanding.ResultWeek:  reporting.Week,
		understanding.ResultMonth: reporting.Month,
	}
)

// UseInterpreter branche un modèle pour les phrases que les règles ne comprennent
// pas (FR-003). Sans appel, seules les règles s'appliquent.
// Le changement est possible à chaud, depuis le back-office (FR-028) ; nil retire le modèle.
func (e *Engine) UseInterpreter(interpreter understanding.Interpreter) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.interpreter = interpreter
}

// interpret demande au modèle de classer la phrase. Panne ou doute : on fait
// répéter. Une opération reste soumise à relecture et confirmation (FR-007).
func (e *Engine) interpret(ctx context.Context, s *session, msg Message) (string, error) {
	if e.interpreter == nil {
		return messages.Repeat, nil
	}
	text := normalize(msg.Text)
	found, err := e.interpreter.Interpret(ctx, msg.Text)
	if err != nil {
		slog.WarnContext(ctx, "compréhension indisponible", "error", err)
		return messages.Repeat, nil
	}
	if kind, ok := modelKinds[found.Intent]; ok {
		return e.propose(ctx, s, msg, heard{kind: kind, label: labelFor(text, found.Product)})
	}
	if period, ok := modelPeriods[found.Intent]; ok {
		return e.result(ctx, msg.MerchantID, period)
	}
	switch found.Intent {
	case understanding.Balance:
		return e.balance(ctx, msg.MerchantID)
	case understanding.Owed:
		return e.owedNow(ctx, msg.MerchantID)
	}
	return messages.Repeat, nil
}

// labelFor préfère le libellé lu par les règles ; le produit du modèle n'est gardé
// que s'il figure dans la phrase, contre les inventions.
func labelFor(text, product string) string {
	if label := labelOf(text); label != "" {
		return label
	}
	if word := normalize(strings.TrimSpace(product)); word != "" && strings.Contains(text, word) {
		return word
	}
	return ""
}
