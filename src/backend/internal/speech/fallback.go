package speech

import (
	"context"
	"errors"
	"log/slog"
)

// fallback essaie les fournisseurs de transcription dans l'ordre (FR-043).
//
// Pattern : Chain of Responsibility.
type fallback struct{ chain []Transcriber }

// Fallback assemble une liste ordonnée en un seul Transcriber ; nil si la liste est vide.
func Fallback(chain ...Transcriber) Transcriber {
	switch len(chain) {
	case 0:
		return nil
	case 1:
		return chain[0]
	}
	return &fallback{chain: chain}
}

// Transcribe implémente Transcriber. Les erreurs ne contiennent ni l'audio ni la réponse.
func (f *fallback) Transcribe(ctx context.Context, audio Audio) (Transcript, error) {
	var failures []error
	for i, next := range f.chain {
		heard, err := next.Transcribe(ctx, audio)
		if err == nil {
			return heard, nil
		}
		if ctx.Err() != nil {
			return Transcript{}, err
		}
		slog.WarnContext(ctx, "fournisseur de transcription en échec, relais au suivant", "rang", i, "error", err)
		failures = append(failures, err)
	}
	return Transcript{}, errors.Join(failures...)
}
