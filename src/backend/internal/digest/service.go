// Package digest envoie le bilan du soir à l'heure choisie, une seule fois par jour (FR-032).
//
// Le planificateur vit dans l'API mais derrière des ports : la source du texte, l'envoi et le marqueur
// du jour. Remplacer l'envoi « boîte locale » par WhatsApp ou le marqueur par PostgreSQL ne touche pas
// ce fichier (ADR-006, architecture §8).
package digest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"mamancompta/internal/profile"
)

// Source fournit le consentement et le texte du bilan ; satisfait par conversation.Engine.
type Source interface {
	HasConsent(merchantID string) bool
	Digest(ctx context.Context, merchantID string) (string, error)
}

// Sender envoie un message à l'initiative du système.
//
// Pattern : Adapter (boîte locale pour la démonstration, WhatsApp au pilote).
type Sender interface {
	Send(ctx context.Context, merchantID, text string) error
}

// Dependencies réunit ce qu'il faut au service.
type Dependencies struct {
	Profiles interface {
		List(ctx context.Context) ([]profile.Profile, error)
	}
	Source  Source
	Sender  Sender
	Markers Markers
	Now     func() time.Time
}

// Service décide qui reçoit son bilan maintenant.
type Service struct{ deps Dependencies }

// NewService assemble le service.
func NewService(deps Dependencies) *Service { return &Service{deps: deps} }

// Run vérifie toutes les interval jusqu'à l'arrêt de ctx.
func (s *Service) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := s.RunDue(ctx); err != nil {
			slog.ErrorContext(ctx, "bilan du soir en échec", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunDue envoie les bilans dont l'heure est passée et qui ne sont pas encore partis aujourd'hui.
// Les échecs d'une commerçante n'empêchent pas les autres ; ils sont réunis dans l'erreur retournée.
func (s *Service) RunDue(ctx context.Context) error {
	all, err := s.deps.Profiles.List(ctx)
	if err != nil {
		return fmt.Errorf("lecture des profils : %w", err)
	}
	now := s.deps.Now().UTC()
	var failures []error
	for _, p := range all {
		if !s.due(p, now) {
			continue
		}
		if err := s.sendTo(ctx, p.MerchantID, now); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// due : bilan actif, heure passée, consentement donné (FR-018).
func (s *Service) due(p profile.Profile, now time.Time) bool {
	return p.DigestEnabled && now.Hour() >= p.DigestHour && s.deps.Source.HasConsent(p.MerchantID)
}

// sendTo réserve le jour avant d'envoyer : un second passage ne peut plus doubler l'envoi.
func (s *Service) sendTo(ctx context.Context, merchantID string, now time.Time) error {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	attempt, ok, err := s.deps.Markers.Begin(ctx, merchantID, day, now)
	if err != nil || !ok {
		return err
	}
	err = s.deliver(ctx, merchantID)
	status := Sent
	if err != nil {
		status = Failed
		if attempt >= MaxAttempts {
			// Aucune donnée personnelle dans le journal technique (NFR-011).
			// Le coach sera prévenu quand le lot coach existera.
			slog.ErrorContext(ctx, "bilan du soir abandonné", "attempts", attempt)
		}
	}
	if finishErr := s.deps.Markers.Finish(ctx, merchantID, day, status); finishErr != nil {
		return errors.Join(err, finishErr)
	}
	return err
}

func (s *Service) deliver(ctx context.Context, merchantID string) error {
	text, err := s.deps.Source.Digest(ctx, merchantID)
	if err != nil {
		return fmt.Errorf("calcul du bilan : %w", err)
	}
	if err := s.deps.Sender.Send(ctx, merchantID, text); err != nil {
		return fmt.Errorf("envoi du bilan : %w", err)
	}
	return nil
}
