package activity

import (
	"context"
	"time"
)

// Auditor garde la trace de qui a vidé les logs (FR-031) : le vidage lui-même ne laisse rien d'autre.
type Auditor interface {
	RecordClear(actor string) error
}

// Service est la lecture de l'activité pour le back-office, et son vidage (FR-044).
type Service struct {
	repo  Repository
	now   func() time.Time
	audit Auditor
}

// NewService crée le service. audit est facultatif (nil : sans back-office, personne ne peut vider).
func NewService(repo Repository, now func() time.Time, audit Auditor) *Service {
	return &Service{repo: repo, now: now, audit: audit}
}

// Clear supprime toutes les traces. La trace de qui l'a fait est écrite AVANT, dans le journal d'audit qui,
// lui, ne se vide jamais : si elle échoue, rien n'est supprimé.
func (s *Service) Clear(ctx context.Context, actor string) error {
	if s.audit != nil {
		if err := s.audit.RecordClear(actor); err != nil {
			return err
		}
	}
	return s.repo.Clear(ctx)
}

// Recent rend les traces du filtre, les plus récentes d'abord, bornées à MaxList.
func (s *Service) Recent(ctx context.Context, filter Filter) ([]Event, error) {
	if filter.Limit <= 0 || filter.Limit > MaxList {
		filter.Limit = MaxList
	}
	return s.repo.List(ctx, filter)
}
