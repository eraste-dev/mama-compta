package assistant

import (
	"context"
	"errors"
	"log/slog"
)

// fallback essaie les modèles dans l'ordre : le premier qui répond sert (FR-043). Pattern : Chain of Responsibility.
type fallback struct{ chain []Assistant }

// Fallback assemble une liste ordonnée ; nil si elle est vide.
func Fallback(chain ...Assistant) Assistant {
	switch len(chain) {
	case 0:
		return nil
	case 1:
		return chain[0]
	}
	return &fallback{chain: chain}
}

// Reply implémente Assistant. Les erreurs ne contiennent jamais la question.
func (f *fallback) Reply(ctx context.Context, request Request) (string, error) {
	var failures []error
	for i, next := range f.chain {
		answer, err := next.Reply(ctx, request)
		if err == nil {
			return answer, nil
		}
		slog.WarnContext(ctx, "assistant en échec, suivant", "rang", i, "error", err)
		failures = append(failures, err)
	}
	return "", errors.Join(failures...)
}
