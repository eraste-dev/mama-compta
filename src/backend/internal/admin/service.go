package admin

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"net/url"
	"slices"
	"sync"
	"time"

	"mamancompta/internal/config"
)

// roles fixe l'ordre d'affichage.
var roles = []string{config.RoleLLM, config.RoleSTT}

// Service applique les choix de l'administrateur (FR-028, FR-030, FR-031).
// Seuls les fournisseurs du fichier de configuration sont connus : une adresse ne peut
// pas être choisie depuis le back-office.
type Service struct {
	mu           sync.Mutex
	catalog      map[string][]config.Provider
	active       map[string]string
	tested       map[string]time.Time // « rôle/nom » → dernier test réussi
	settingsPath string
	audit        *Audit
	probe        Probe
	apply        Apply
	now          func() time.Time
}

// NewService reprend le choix conservé, s'il est encore valide, et l'applique.
// Erreur : réglages illisibles.
func NewService(d Deps) (*Service, error) {
	choices, err := loadChoices(d.SettingsPath)
	if err != nil {
		return nil, err
	}
	s := &Service{
		catalog: d.Config.Catalog, active: maps.Clone(d.Config.Active), tested: map[string]time.Time{},
		settingsPath: d.SettingsPath, audit: d.Audit, probe: d.Probe, apply: d.Apply, now: d.Now,
	}
	for _, role := range roles {
		name, saved := choices[role]
		provider, err := s.resolve(role, name)
		if saved && name != s.active[role] && err == nil {
			s.active[role] = name
			s.apply(role, provider)
		} else if saved && err != nil {
			slog.Warn("choix conservé ignoré", "role", role, "provider", name, "error", err)
		}
	}
	return s, nil
}

// resolve retourne le fournisseur d'un nom ; nil pour « sans IA ». Il refuse un nom
// inconnu ou un fournisseur dont la clé manque.
func (s *Service) resolve(role, name string) (*config.Provider, error) {
	if name == config.Rules && slices.Contains(roles, role) {
		return nil, nil
	}
	for _, p := range s.catalog[role] {
		if p.Name != name {
			continue
		}
		if p.KeyMissing {
			return nil, ErrKeyMissing
		}
		return &p, nil
	}
	return nil, ErrUnknownProvider
}

// Providers décrit, par rôle, « sans IA » puis les fournisseurs du fichier.
func (s *Service) Providers() []RoleView {
	s.mu.Lock()
	defer s.mu.Unlock()
	views := make([]RoleView, 0, len(roles))
	for _, role := range roles {
		rules := ProviderView{Name: config.Rules, Active: s.active[role] == config.Rules}
		view := RoleView{Role: role, Active: s.active[role], Providers: []ProviderView{rules}}
		for _, p := range s.catalog[role] {
			host := ""
			if address, err := url.Parse(p.BaseURL); err == nil {
				host = address.Hostname()
			}
			view.Providers = append(view.Providers, ProviderView{
				Name: p.Name, Model: p.Model, Host: host, ExternalData: p.ExternalData,
				KeyMissing: p.KeyMissing, Active: s.active[role] == p.Name,
				TestedAt: s.validTest(role, p.Name),
			})
		}
		views = append(views, view)
	}
	return views
}

// validTest retourne l'heure d'un test réussi encore valable.
func (s *Service) validTest(role, name string) *time.Time {
	at, ok := s.tested[role+"/"+name]
	if !ok || s.now().Sub(at) > testValidity {
		return nil
	}
	return &at
}

// Test essaie un fournisseur et journalise le résultat (FR-030, FR-031).
// Erreurs : ErrUnknownProvider, ErrKeyMissing, ou échec d'écriture du journal.
func (s *Service) Test(ctx context.Context, role, name, actor string) (TestResult, error) {
	provider, err := s.resolve(role, name)
	if err != nil || provider == nil {
		return TestResult{}, orUnknown(err)
	}
	started := s.now()
	probeErr := s.probe(ctx, role, *provider)
	latency := s.now().Sub(started).Milliseconds()
	result := TestResult{OK: probeErr == nil, LatencyMs: latency, Detail: "ok"}
	if probeErr != nil {
		result.Detail = "unreachable"
		if isUnexpected(probeErr) {
			result.Detail = "unexpected"
		}
		slog.WarnContext(ctx, "test de fournisseur échoué",
			"role", role, "provider", name, "detail", result.Detail)
	}
	event := Event{At: started, Actor: actor, Action: "test", Role: role, To: name,
		Result: "ok", Detail: result.Detail}
	if !result.OK {
		event.Result = "failed"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if result.OK {
		s.tested[role+"/"+name] = started
	}
	return result, s.record(event)
}

// Activate met un fournisseur en service. Il faut un test récent, la clé présente et, hors
// de la machine, l'accord explicite (FR-030, NFR-007). La trace est écrite avant le
// changement : sans trace, pas de changement (FR-031).
func (s *Service) Activate(_ context.Context, req Activation, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	provider, err := s.resolve(req.Role, req.Name)
	if err == nil {
		err = s.checkReady(req, provider)
	}
	event := Event{At: s.now(), Actor: actor, Action: "activate", Role: req.Role,
		From: s.active[req.Role], To: req.Name, Result: "ok"}
	if err != nil {
		event.Result, event.Detail = "refused", reasonOf(err)
		return s.refuse(event, err)
	}
	if err := s.record(event); err != nil {
		return err
	}
	choices, _ := loadChoices(s.settingsPath)
	choices[req.Role] = req.Name
	if err := saveChoices(s.settingsPath, choices); err != nil {
		return fmt.Errorf("choix non conservé : %w", err)
	}
	s.active[req.Role] = req.Name
	s.apply(req.Role, provider)
	return nil
}

// checkReady applique les conditions d'activation d'un fournisseur réel.
func (s *Service) checkReady(req Activation, provider *config.Provider) error {
	if provider == nil {
		return nil // « sans IA » ne demande ni test ni accord
	}
	if s.validTest(req.Role, req.Name) == nil {
		return ErrNotTested
	}
	if provider.ExternalData && !req.AcceptsExternalData {
		return ErrConsentRequired
	}
	return nil
}
