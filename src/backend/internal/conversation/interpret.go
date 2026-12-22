package conversation

import (
	"context"
	"log/slog"
	"strings"

	"mamancompta/internal/assistant"
	"mamancompta/internal/entries"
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

// UseInterpreter branche le modèle qui lit chaque nouvelle phrase avant les règles (FR-003, ADR-007).
// Sans modèle, ou s'il est en panne, seules les règles s'appliquent.
// Le changement est possible à chaud, depuis le back-office (FR-028) ; nil retire le modèle.
func (e *Engine) UseInterpreter(interpreter understanding.Interpreter) {
	e.rewire(func(w *wiring) { w.interpreter = interpreter })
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

// UseAssistant branche le modèle qui répond aux questions hors comptabilité (ADR-008). Il ne voit que la
// question, jamais le journal, et ne peut rien écrire. nil le retire ; le changement est possible à chaud (FR-043).
func (e *Engine) UseAssistant(a assistant.Assistant) {
	e.rewire(func(w *wiring) { w.assistant = a })
}

// Helper retrouve les textes d'aide de l'application proches d'une question (ADR-008, base d'aide locale).
// Port côté consommateur ; en panne ou sans réponse proche, l'assistant répond sans eux.
type Helper interface {
	Find(ctx context.Context, question string) ([]string, error)
}

// UseHelp branche la base d'aide ; nil la retire. Changement possible à chaud (FR-043).
func (e *Engine) UseHelp(h Helper) {
	e.rewire(func(w *wiring) { w.help = h })
}

// helpFor cherche l'aide utile à la question ; une panne n'empêche jamais de répondre.
func (e *Engine) helpFor(ctx context.Context, question string) []string {
	help := e.wired().help
	if help == nil {
		return nil
	}
	found, err := help.Find(ctx, question)
	if err != nil {
		slog.WarnContext(ctx, "base d'aide indisponible", "error", err)
		return nil
	}
	return found
}
