package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"mamancompta/internal/config"
)

type harness struct {
	t       *testing.T
	service *Service
	clock   *clock
	applied []string
	probeOK bool
	dir     string
	audit   *Audit
}

func catalog() config.Config {
	return config.Config{
		Catalog: map[string][]config.Provider{
			config.RoleLLM: {
				{Name: "local", BaseURL: "http://localhost:11434/v1", Model: "small"},
				{Name: "nokey", BaseURL: "https://api.example.com/v1", Model: "big", ExternalData: true, KeyMissing: true},
				{Name: "online", BaseURL: "https://api.example.com/v1", Model: "big", APIKey: "k", ExternalData: true},
			},
			config.RoleSTT: {{Name: "whisper", BaseURL: "http://stt:8080/v1", Model: "small"}},
		},
		Active: map[string]string{config.RoleLLM: config.Rules, config.RoleSTT: "whisper"},
	}
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{t: t, probeOK: true, dir: t.TempDir(),
		clock: &clock{now: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)}}
	audit, err := OpenAudit("")
	if err != nil {
		t.Fatal(err)
	}
	h.audit = audit
	h.service = h.build()
	return h
}

func (h *harness) build() *Service {
	service, err := NewService(Deps{
		Config: catalog(), SettingsPath: filepath.Join(h.dir, "settings.json"), Audit: h.audit, Now: h.clock.Now,
		Probe: func(context.Context, string, config.Provider) error {
			if h.probeOK {
				return nil
			}
			return errors.New("injoignable")
		},
		Apply: func(role string, p *config.Provider) {
			name := config.Rules
			if p != nil {
				name = p.Name
			}
			h.applied = append(h.applied, role+"="+name)
		},
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return service
}

func (h *harness) activate(role, name string, ack bool) error {
	return h.service.Activate(context.Background(), Activation{Role: role, Name: name, AcceptsExternalData: ack}, "admin")
}

func (h *harness) test(role, name string) TestResult {
	result, err := h.service.Test(context.Background(), role, name, "admin")
	if err != nil {
		h.t.Fatal(err)
	}
	return result
}

// FR-030.
func TestActivationNeedsASuccessfulTest(t *testing.T) {
	h := newHarness(t)
	if err := h.activate(config.RoleLLM, "local", false); !errors.Is(err, ErrNotTested) {
		t.Fatalf("attendu : non testé ; %v", err)
	}
	if len(h.applied) != 0 {
		t.Fatalf("rien ne devait changer : %v", h.applied)
	}
}

func TestSuccessfulTestThenActivationApplies(t *testing.T) {
	h := newHarness(t)
	if result := h.test(config.RoleLLM, "local"); !result.OK {
		t.Fatalf("test : %+v", result)
	}
	if err := h.activate(config.RoleLLM, "local", false); err != nil {
		t.Fatal(err)
	}
	if len(h.applied) != 1 || h.applied[0] != "llm=local" {
		t.Fatalf("appliqué : %v", h.applied)
	}
}

func TestFailedTestDoesNotAllowActivation(t *testing.T) {
	h := newHarness(t)
	h.probeOK = false
	if result := h.test(config.RoleLLM, "local"); result.OK || result.Detail != "unreachable" {
		t.Fatalf("test : %+v", result)
	}
	if err := h.activate(config.RoleLLM, "local", false); !errors.Is(err, ErrNotTested) {
		t.Fatalf("%v", err)
	}
}

func TestUnexpectedAnswerIsReportedAsSuch(t *testing.T) {
	h := newHarness(t)
	h.service.probe = func(context.Context, string, config.Provider) error { return ErrUnexpected }
	if result := h.test(config.RoleLLM, "local"); result.OK || result.Detail != "unexpected" {
		t.Fatalf("test : %+v", result)
	}
}

func TestTestResultExpires(t *testing.T) {
	h := newHarness(t)
	h.test(config.RoleLLM, "local")
	h.clock.now = h.clock.now.Add(testValidity + time.Minute)
	if err := h.activate(config.RoleLLM, "local", false); !errors.Is(err, ErrNotTested) {
		t.Fatalf("%v", err)
	}
}

// FR-030, NFR-007.
func TestExternalProviderNeedsAnExplicitAgreement(t *testing.T) {
	h := newHarness(t)
	h.test(config.RoleLLM, "online")
	if err := h.activate(config.RoleLLM, "online", false); !errors.Is(err, ErrConsentRequired) {
		t.Fatalf("%v", err)
	}
	if err := h.activate(config.RoleLLM, "online", true); err != nil {
		t.Fatal(err)
	}
}

func TestProviderWithoutKeyCannotBeTestedNorActivated(t *testing.T) {
	h := newHarness(t)
	if _, err := h.service.Test(context.Background(), config.RoleLLM, "nokey", "admin"); !errors.Is(err, ErrKeyMissing) {
		t.Fatalf("test : %v", err)
	}
	if err := h.activate(config.RoleLLM, "nokey", true); !errors.Is(err, ErrKeyMissing) {
		t.Fatalf("activation : %v", err)
	}
}

// FR-028, NFR-005 : seuls les noms du fichier sont connus.
func TestUnknownProviderOrRoleIsRefused(t *testing.T) {
	h := newHarness(t)
	if err := h.activate(config.RoleLLM, "http://evil.example", true); !errors.Is(err, ErrUnknownProvider) {
		t.Fatalf("%v", err)
	}
	if err := h.activate("autre", "local", true); !errors.Is(err, ErrUnknownProvider) {
		t.Fatalf("%v", err)
	}
	if _, err := h.service.Test(context.Background(), config.RoleLLM, "absent", "admin"); !errors.Is(err, ErrUnknownProvider) {
		t.Fatalf("%v", err)
	}
}

func TestRulesNeedNoTest(t *testing.T) {
	h := newHarness(t)
	h.test(config.RoleLLM, "local")
	_ = h.activate(config.RoleLLM, "local", false)
	if err := h.activate(config.RoleLLM, config.Rules, false); err != nil {
		t.Fatal(err)
	}
	if h.applied[len(h.applied)-1] != "llm=rules" {
		t.Fatalf("appliqué : %v", h.applied)
	}
}

// FR-028 : le choix survit à un redémarrage.
func TestChoiceIsRestoredAtStartup(t *testing.T) {
	h := newHarness(t)
	h.test(config.RoleLLM, "local")
	_ = h.activate(config.RoleLLM, "local", false)
	h.applied = nil
	h.service = h.build()
	if len(h.applied) != 1 || h.applied[0] != "llm=local" {
		t.Fatalf("restauré : %v", h.applied)
	}
	if got := h.service.Providers()[0].Active; got != "local" {
		t.Fatalf("actif : %q", got)
	}
}

// FR-031.
func TestEverythingIsAudited(t *testing.T) {
	h := newHarness(t)
	_ = h.activate(config.RoleLLM, "local", false)
	h.test(config.RoleLLM, "local")
	_ = h.activate(config.RoleLLM, "local", false)
	events := h.audit.List()
	want := []string{"activate:refused", "test:ok", "activate:ok"}
	if len(events) != len(want) {
		t.Fatalf("événements : %+v", events)
	}
	for i, e := range events {
		if e.Action+":"+e.Result != want[i] || e.Actor != "admin" {
			t.Fatalf("événement %d : %+v", i, e)
		}
	}
	if events[2].From != config.Rules || events[2].To != "local" {
		t.Fatalf("avant/après : %+v", events[2])
	}
}

func TestProvidersViewShowsRulesAndNeverTheKey(t *testing.T) {
	h := newHarness(t)
	roles := h.service.Providers()
	llm := roles[0]
	if llm.Role != config.RoleLLM || llm.Active != config.Rules || len(llm.Providers) != 4 {
		t.Fatalf("vue : %+v", llm)
	}
	if llm.Providers[0].Name != config.Rules {
		t.Fatalf("« sans IA » doit venir en premier : %+v", llm.Providers[0])
	}
	for _, p := range llm.Providers {
		if p.Name == "online" && (p.Host != "api.example.com" || !p.ExternalData) {
			t.Fatalf("online : %+v", p)
		}
	}
}
