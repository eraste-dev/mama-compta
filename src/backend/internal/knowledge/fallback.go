package knowledge

import (
	"context"
	"errors"
	"log/slog"
)

// fallback essaie les modèles de vecteurs dans l'ordre (FR-043). Pattern : Chain of Responsibility.
// Les vecteurs de deux modèles ne se comparent pas : l'index se refait si la liste change (voir Index).
type fallback struct{ chain []Embedder }

// Fallback assemble une liste ordonnée ; nil si elle est vide.
func Fallback(chain ...Embedder) Embedder {
	switch len(chain) {
	case 0:
		return nil
	case 1:
		return chain[0]
	}
	return &fallback{chain: chain}
}

// Embed implémente Embedder. Les erreurs ne contiennent jamais les textes.
func (f *fallback) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	var failures []error
	for i, next := range f.chain {
		vectors, err := next.Embed(ctx, texts)
		if err == nil {
			return vectors, nil
		}
		slog.WarnContext(ctx, "modèle de vecteurs en échec, suivant", "rang", i, "error", err)
		failures = append(failures, err)
	}
	return nil, errors.Join(failures...)
}
