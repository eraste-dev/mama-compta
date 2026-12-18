package understanding

import (
	"context"
	"errors"
	"log/slog"
)

// fallback essaie les fournisseurs dans l'ordre : le premier qui répond sert, les suivants prennent le relais (FR-043).
//
// Pattern : Chain of Responsibility.
type fallback struct{ chain []Interpreter }

// Fallback assemble une liste ordonnée en un seul Interpreter ; nil si la liste est vide. Une liste d'un seul
// élément le retourne tel quel.
func Fallback(chain ...Interpreter) Interpreter {
	switch len(chain) {
	case 0:
		return nil
	case 1:
		return chain[0]
	}
	return &fallback{chain: chain}
}

// Interpret implémente Interpreter. Les erreurs ne contiennent ni la phrase ni la réponse : on les journalise telles quelles.
func (f *fallback) Interpret(ctx context.Context, text string) (Interpretation, error) {
	var failures []error
	for i, next := range f.chain {
		found, err := next.Interpret(ctx, text)
		if err == nil {
			return found, nil
		}
		if ctx.Err() != nil {
			return Interpretation{}, err
		}
		slog.WarnContext(ctx, "fournisseur de compréhension en échec, relais au suivant", "rang", i, "error", err)
		failures = append(failures, err)
	}
	return Interpretation{}, errors.Join(failures...)
}
