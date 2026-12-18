package conversation

import (
	"strings"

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
	e.mu.Lock()
	defer e.mu.Unlock()
	e.interpreter = interpreter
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
