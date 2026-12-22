package aiconfig

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"
)

// ChainRequest est la demande de remplacer la liste d'une action ; le premier modèle est utilisé en premier.
type ChainRequest struct {
	Action              Action
	ModelIDs            []string
	AcceptsExternalData bool
}

// Test essaie un modèle avec une phrase fictive et journalise le résultat (FR-030, FR-031).
// Erreurs : ErrUnknownModel, ErrKeyMissing, ErrNoProbe, ou échec d'écriture du journal.
func (s *Service) Test(ctx context.Context, modelID, actor string) (TestResult, error) {
	providers, models, err := s.index(ctx)
	if err != nil {
		return TestResult{}, err
	}
	model, ok := models[modelID]
	if !ok {
		return TestResult{}, ErrUnknownModel
	}
	resolved := s.resolve(providers[model.ProviderID], model)
	if resolved.KeyMissing {
		return TestResult{}, ErrKeyMissing
	}
	started := s.d.Now()
	probeErr := s.d.Probe(ctx, model.Kind, resolved)
	if errors.Is(probeErr, ErrNoProbe) {
		return TestResult{}, probeErr
	}
	result := TestResult{OK: probeErr == nil, LatencyMs: s.d.Now().Sub(started).Milliseconds(), Detail: "ok"}
	if probeErr != nil {
		result.Detail = "unreachable"
		if errors.Is(probeErr, ErrUnexpected) {
			result.Detail = "unexpected"
		}
		slog.WarnContext(ctx, "test de modèle échoué", "model", model.Name, "detail", result.Detail)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	outcome := "ok"
	if !result.OK {
		outcome = "failed"
	} else if err := s.d.Repo.MarkTested(ctx, modelID, started, result.LatencyMs); err != nil {
		return result, err
	}
	return result, s.record(actor, "test", model.Name, outcome, result.Detail)
}

// SetChain remplace la liste ordonnée d'une action (FR-043). Pour chaque modèle AJOUTÉ : bon genre, test récent,
// variable de clé présente et, s'il sort de la machine, accord explicite. Une action réservée à la machine refuse
// tout fournisseur qui fait sortir les données (NFR-007). La trace est écrite avant le changement.
func (s *Service) SetChain(ctx context.Context, req ChainRequest, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	target := string(req.Action)
	if err := s.checkChain(ctx, req); err != nil {
		return s.refuse(actor, "chain_set", target, err)
	}
	if err := s.record(actor, "chain_set", target, "ok", ""); err != nil {
		return err
	}
	if err := s.d.Repo.SetChain(ctx, req.Action, req.ModelIDs); err != nil {
		return err
	}
	return s.applyAction(ctx, req.Action)
}

// checkChain applique toutes les conditions d'une liste.
func (s *Service) checkChain(ctx context.Context, req ChainRequest) error {
	info, ok := InfoOf(req.Action)
	if !ok {
		return ErrUnknownAction
	}
	providers, models, err := s.index(ctx)
	if err != nil {
		return err
	}
	current, err := s.d.Repo.Chain(ctx, req.Action)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, id := range req.ModelIDs {
		if seen[id] {
			return ErrDuplicate
		}
		seen[id] = true
		model, known := models[id]
		if !known {
			return ErrUnknownModel
		}
		if err := s.checkEntry(info, model, providers[model.ProviderID], !slices.Contains(current, id), req); err != nil {
			return err
		}
	}
	return nil
}

// checkEntry contrôle un modèle de la liste ; added : il n'y était pas avant, donc test et accord sont exigés.
func (s *Service) checkEntry(info ActionInfo, model Model, provider Provider, added bool, req ChainRequest) error {
	switch {
	case model.Kind != info.Kind:
		return ErrWrongKind
	case info.LocalOnly && provider.ExternalData:
		return ErrLocalOnly
	case !added:
		return nil
	case !validTest(model, s.d.Now()):
		return ErrNotTested
	case s.resolve(provider, model).KeyMissing: // clé saisie ou variable d'environnement
		return ErrKeyMissing
	case provider.ExternalData && !req.AcceptsExternalData:
		return ErrConsentRequired
	}
	return nil
}

// validTest dit si le test réussi du modèle est assez récent pour autoriser son ajout.
func validTest(model Model, now time.Time) bool {
	return !model.TestedAt.IsZero() && now.Sub(model.TestedAt) <= testValidity
}
