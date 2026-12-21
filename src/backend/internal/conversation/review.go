package conversation

import (
	"context"
	"log/slog"

	"mamancompta/internal/messages"
	"mamancompta/internal/review"
)

// unclearLimit : au deuxième « répétez » de suite, une personne prend le relais.
const unclearLimit = 2

// UseReviewer branche la file de revue humaine (FR-016). nil la retire.
func (e *Engine) UseReviewer(reviewer Reviewer) {
	e.rewire(func(w *wiring) { w.reviewer = reviewer })
}

// dispatch décide du sort d'un message : revue humaine si la transcription doute ou si
// le système n'a pas compris deux fois de suite, sinon chemin ordinaire (FR-016).
// Le seuil de confiance ne voit pas les phrases inventées avec assurance ; le double
// « répétez » les rattrape.
func (e *Engine) dispatch(ctx context.Context, s *session, msg Message) (string, error) {
	if msg.Doubtful {
		return e.escalate(ctx, s, msg, review.LowConfidence), nil
	}
	reply, err := e.route(ctx, s, msg)
	if err != nil {
		return "", err
	}
	if reply != messages.Repeat {
		s.unclear = 0
		return reply, nil
	}
	if s.unclear++; s.unclear < unclearLimit {
		return reply, nil
	}
	return e.escalate(ctx, s, msg, review.UnclearTwice), nil
}

// escalate envoie le texte à la revue. Sans file branchée, ou avant le consentement
// (FR-018 : rien n'est gardé), on fait seulement répéter. Si la file échoue, l'erreur est
// journalisée sans le texte et la commerçante est invitée à redire (NFR-002).
func (e *Engine) escalate(ctx context.Context, s *session, msg Message, reason review.Reason) string {
	reviewer := e.wired().reviewer
	if reviewer == nil || s.consent == nil {
		return messages.Repeat
	}
	submission := review.Submission{MerchantID: msg.MerchantID, Text: msg.Text, Reason: reason}
	if _, err := reviewer.Submit(ctx, submission); err != nil {
		slog.ErrorContext(ctx, "revue humaine impossible", "error", err, "reason", string(reason))
		return messages.ReviewFailed
	}
	s.unclear = 0
	return messages.HumanReview
}
