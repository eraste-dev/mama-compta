package aiconfig_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"mamancompta/internal/aiconfig"
	"mamancompta/internal/aiconfig/aitest"
	"mamancompta/internal/config"
)

var ctx = context.Background()

type fakeAudit struct{ events []aiconfig.Event }

func (f *fakeAudit) Record(e aiconfig.Event) error { f.events = append(f.events, e); return nil }

// harness assemble un service de test : environnement fictif, sonde qui réussit, application notée par action.
type harness struct {
	svc     *aiconfig.Service
	audit   *fakeAudit
	applied map[aiconfig.Action][]string
	probe   error
	clock   time.Time
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{audit: &fakeAudit{}, applied: map[aiconfig.Action][]string{}, clock: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	env := map[string]string{"ONLINE_KEY": "secret-fictif"}
	h.svc = aiconfig.NewService(aiconfig.Deps{
		Repo:   aiconfig.NewMemory(),
		Getenv: func(k string) string { return env[k] },
		Probe:  func(context.Context, aiconfig.Kind, config.Provider) error { return h.probe },
		Apply: func(a aiconfig.Action, chain []config.Provider) {
			names := []string{}
			for _, p := range chain {
				names = append(names, p.Name+"/"+p.Model)
			}
			h.applied[a] = names
		},
		Audit: h.audit,
		Now:   func() time.Time { return h.clock },
	})
	return h
}

func (h *harness) provider(t *testing.T, name, url string, external bool, keyEnv string) string {
	t.Helper()
	id, err := h.svc.SaveProvider(ctx, aiconfig.ProviderInput{Name: name, Type: "openai_compatible", BaseURL: url,
		ExternalData: external, APIKeyEnv: keyEnv}, "admin")
	if err != nil {
		t.Fatalf("fournisseur %s : %v", name, err)
	}
	return id
}

func (h *harness) model(t *testing.T, providerID, name string, kind aiconfig.Kind) string {
	t.Helper()
	id, err := h.svc.SaveModel(ctx, aiconfig.ModelInput{ProviderID: providerID, Name: name, Kind: kind}, "admin")
	if err != nil {
		t.Fatalf("modèle %s : %v", name, err)
	}
	return id
}

func (h *harness) tested(t *testing.T, modelID string) {
	t.Helper()
	if result, err := h.svc.Test(ctx, modelID, "admin"); err != nil || !result.OK {
		t.Fatalf("test : %+v %v", result, err)
	}
}

const (
	localURL  = "http://host.docker.internal:11434/v1"
	onlineURL = "https://openrouter.example/api/v1"
)

// FR-042 : un fournisseur créé n'est utilisé par aucune action et n'est pas testé.
func TestACreatedProviderIsUnusedAndUntested(t *testing.T) {
	h := newHarness(t)
	id := h.provider(t, "nouveau-local", localURL, false, "")
	h.model(t, id, "qwen3.5:4b", aiconfig.KindText)

	view, _ := h.svc.View(ctx)

	if len(view.Providers) != 1 || view.Providers[0].Models[0].TestedAt != nil {
		t.Fatalf("vue : %+v", view.Providers)
	}
	for _, action := range view.Actions {
		if len(action.Chain) != 0 {
			t.Fatalf("%s utilise un modèle : %+v", action.Action, action.Chain)
		}
	}
}

// FR-042 : modifier un modèle ou l'adresse d'un fournisseur remet les tests à zéro.
func TestEditingAModelOrAProviderResetsTheTest(t *testing.T) {
	h := newHarness(t)
	pid := h.provider(t, "local", localURL, false, "")
	mid := h.model(t, pid, "qwen3.5:4b", aiconfig.KindText)
	h.tested(t, mid)

	_, _ = h.svc.SaveModel(ctx, aiconfig.ModelInput{ID: mid, ProviderID: pid, Name: "qwen3.5:9b", Kind: aiconfig.KindText}, "admin")
	if view, _ := h.svc.View(ctx); view.Providers[0].Models[0].TestedAt != nil {
		t.Fatal("le test aurait dû être remis à zéro après le changement de modèle")
	}

	h.tested(t, mid)
	_, _ = h.svc.SaveProvider(ctx, aiconfig.ProviderInput{ID: pid, Name: "local", Type: "openai_compatible",
		BaseURL: "http://localhost:11434/v1"}, "admin")
	if view, _ := h.svc.View(ctx); view.Providers[0].Models[0].TestedAt != nil {
		t.Fatal("le test aurait dû être remis à zéro après le changement d'adresse")
	}
}

// FR-042, NFR-005 : adresses refusées, variable de clé inconnue refusée (une clé collée ne serait pas conservée).
func TestDangerousSettingsAreRefused(t *testing.T) {
	h := newHarness(t)
	cases := map[string]aiconfig.ProviderInput{
		"ftp":                      {Name: "a", Type: "openai_compatible", BaseURL: "ftp://exemple.test/v1"},
		"identifiant":              {Name: "b", Type: "openai_compatible", BaseURL: "https://user:pass@exemple.test/v1", ExternalData: true},
		"métadonnées":              {Name: "c", Type: "openai_compatible", BaseURL: "http://169.254.169.254/latest", ExternalData: true},
		"réseau privé":             {Name: "d", Type: "openai_compatible", BaseURL: "http://10.0.0.5:8080/v1", ExternalData: true},
		"hors machine sans accord": {Name: "e", Type: "openai_compatible", BaseURL: onlineURL},
		"http hors machine":        {Name: "f", Type: "openai_compatible", BaseURL: "http://exemple.test/v1", ExternalData: true},
	}
	for label, in := range cases {
		if _, err := h.svc.SaveProvider(ctx, in, "admin"); !errors.Is(err, aiconfig.ErrInvalidAddress) {
			t.Errorf("%s : erreur %v", label, err)
		}
	}
	_, err := h.svc.SaveProvider(ctx, aiconfig.ProviderInput{Name: "g", Type: "openai_compatible", BaseURL: onlineURL,
		ExternalData: true, APIKeyEnv: "SK_COLLEE_PAR_ERREUR_123"}, "admin")
	if !errors.Is(err, aiconfig.ErrKeyMissing) {
		t.Errorf("variable inconnue : %v", err)
	}
	if _, err := h.svc.SaveProvider(ctx, aiconfig.ProviderInput{Name: "h", Type: "openai_compatible", BaseURL: onlineURL,
		ExternalData: true, APIKeyEnv: "sk-or-v1-abc"}, "admin"); !errors.Is(err, aiconfig.ErrInvalidSetting) {
		t.Errorf("clé collée dans le champ : %v", err)
	}
}

// FR-042 : on ne retire pas un fournisseur ou un modèle utilisé.
func TestAUsedProviderOrModelCannotBeRemoved(t *testing.T) {
	h := newHarness(t)
	pid := h.provider(t, "local", localURL, false, "")
	mid := h.model(t, pid, "qwen3.5:4b", aiconfig.KindText)
	h.tested(t, mid)
	if err := h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{mid}}, "admin"); err != nil {
		t.Fatal(err)
	}

	if err := h.svc.DeleteModel(ctx, mid, "admin"); !errors.Is(err, aiconfig.ErrInUse) {
		t.Errorf("modèle : %v", err)
	}
	if err := h.svc.DeleteProvider(ctx, pid, "admin"); !errors.Is(err, aiconfig.ErrInUse) {
		t.Errorf("fournisseur : %v", err)
	}
}

// FR-043 : le premier est utilisé, les suivants sont le secours ; un modèle non testé ne peut pas entrer.
func TestComposingAChainRequiresTestsAndKeepsTheOrder(t *testing.T) {
	h := newHarness(t)
	local := h.model(t, h.provider(t, "local", localURL, false, ""), "qwen3.5:4b", aiconfig.KindText)
	online := h.model(t, h.provider(t, "online", onlineURL, true, "ONLINE_KEY"), "grand-modele", aiconfig.KindText)

	err := h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{local}}, "admin")
	if !errors.Is(err, aiconfig.ErrNotTested) {
		t.Fatalf("non testé : %v", err)
	}
	h.tested(t, local)
	h.tested(t, online)
	err = h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{local, online}}, "admin")
	if !errors.Is(err, aiconfig.ErrConsentRequired) {
		t.Fatalf("sans accord : %v", err)
	}

	err = h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{local, online},
		AcceptsExternalData: true}, "admin")

	if err != nil {
		t.Fatal(err)
	}
	if got := h.applied[aiconfig.Understanding]; len(got) != 2 || got[0] != "local/qwen3.5:4b" || got[1] != "online/grand-modele" {
		t.Fatalf("chaîne appliquée : %v", got)
	}
}

// FR-043, NFR-007 : conversation générale et base d'aide refusent un fournisseur qui fait sortir les données.
func TestLocalOnlyActionsRefuseAnExternalProvider(t *testing.T) {
	h := newHarness(t)
	online := h.model(t, h.provider(t, "online", onlineURL, true, "ONLINE_KEY"), "grand-modele", aiconfig.KindText)
	h.tested(t, online)
	embed := h.model(t, h.provider(t, "online-vecteurs", "https://vecteurs.example/v1", true, ""), "emb", aiconfig.KindEmbedding)
	h.tested(t, embed)

	for _, req := range []aiconfig.ChainRequest{
		{Action: aiconfig.Chat, ModelIDs: []string{online}, AcceptsExternalData: true},
		{Action: aiconfig.Help, ModelIDs: []string{embed}, AcceptsExternalData: true},
	} {
		if err := h.svc.SetChain(ctx, req, "admin"); !errors.Is(err, aiconfig.ErrLocalOnly) {
			t.Errorf("%s : %v", req.Action, err)
		}
	}
}

// FR-043 : un modèle d'un autre genre ne convient pas ; une action inconnue est refusée.
func TestWrongKindAndUnknownActionAreRefused(t *testing.T) {
	h := newHarness(t)
	speech := h.model(t, h.provider(t, "whisper", "http://stt:8080/v1", false, ""), "small", aiconfig.KindSpeech)
	h.tested(t, speech)

	if err := h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{speech}}, "admin"); !errors.Is(err, aiconfig.ErrWrongKind) {
		t.Errorf("genre : %v", err)
	}
	if err := h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: "inconnue"}, "admin"); !errors.Is(err, aiconfig.ErrUnknownAction) {
		t.Errorf("action : %v", err)
	}
}

// FR-043 : une liste vide désactive l'action (retombée sur les règles).
func TestAnEmptyChainDisablesTheAction(t *testing.T) {
	h := newHarness(t)
	mid := h.model(t, h.provider(t, "local", localURL, false, ""), "qwen3.5:4b", aiconfig.KindText)
	h.tested(t, mid)
	_ = h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{mid}}, "admin")

	if err := h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding}, "admin"); err != nil {
		t.Fatal(err)
	}
	if got := h.applied[aiconfig.Understanding]; len(got) != 0 {
		t.Fatalf("chaîne : %v", got)
	}
}

// FR-030 : un test réussi n'est valable que quelques minutes.
func TestATestExpires(t *testing.T) {
	h := newHarness(t)
	mid := h.model(t, h.provider(t, "local", localURL, false, ""), "qwen3.5:4b", aiconfig.KindText)
	h.tested(t, mid)

	h.clock = h.clock.Add(20 * time.Minute)

	if err := h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{mid}}, "admin"); !errors.Is(err, aiconfig.ErrNotTested) {
		t.Fatalf("test expiré : %v", err)
	}
}

// FR-030 : un test échoué ne valide rien.
func TestAFailedTestDoesNotValidate(t *testing.T) {
	h := newHarness(t)
	mid := h.model(t, h.provider(t, "local", localURL, false, ""), "qwen3.5:4b", aiconfig.KindText)
	h.probe = errors.New("hors service")

	result, err := h.svc.Test(ctx, mid, "admin")

	if err != nil || result.OK || result.Detail != "unreachable" {
		t.Fatalf("résultat : %+v %v", result, err)
	}
	if err := h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{mid}}, "admin"); !errors.Is(err, aiconfig.ErrNotTested) {
		t.Fatalf("liste : %v", err)
	}
}

// FR-031 : chaque changement et chaque refus laissent une trace, sans clé, adresse ni phrase.
func TestEveryChangeAndRefusalIsAudited(t *testing.T) {
	h := newHarness(t)
	pid := h.provider(t, "local", localURL, false, "")
	mid := h.model(t, pid, "qwen3.5:4b", aiconfig.KindText)
	_ = h.svc.SetChain(ctx, aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{mid}}, "admin")

	var actions []string
	for _, e := range h.audit.events {
		actions = append(actions, e.Action+":"+e.Result)
		for _, field := range []string{e.Target, e.Detail, e.Actor} {
			if field == localURL || field == "secret-fictif" {
				t.Fatalf("donnée sensible dans le journal : %+v", e)
			}
		}
	}
	want := []string{"provider_save:ok", "model_save:ok", "chain_set:refused"}
	for i, w := range want {
		if actions[i] != w {
			t.Fatalf("journal : %v", actions)
		}
	}
}

// Premier démarrage : le fichier ai.yaml remplit la base ; ensuite la base fait foi.
func TestSeedFillsOnceFromTheFile(t *testing.T) {
	h := newHarness(t)
	cfg := config.Config{
		Catalog: map[string][]config.Provider{
			config.RoleLLM: {{Name: "local", BaseURL: localURL, Model: "qwen3.5:4b", ReasoningEffort: "none"}},
			config.RoleSTT: {{Name: "whisper", BaseURL: "http://stt:8080/v1", Model: "small"}},
		},
		Active: map[string]string{config.RoleLLM: "local", config.RoleSTT: "whisper"},
	}

	if err := h.svc.Seed(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.Seed(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.Start(ctx); err != nil {
		t.Fatal(err)
	}

	view, _ := h.svc.View(ctx)
	if len(view.Providers) != 2 {
		t.Fatalf("fournisseurs : %d", len(view.Providers))
	}
	if len(h.applied[aiconfig.Understanding]) != 1 || len(h.applied[aiconfig.Chat]) != 1 || len(h.applied[aiconfig.Transcription]) != 1 {
		t.Fatalf("chaînes appliquées : %v", h.applied)
	}
	if len(h.applied[aiconfig.Help]) != 0 {
		t.Fatalf("la base d'aide n'a pas de modèle de départ : %v", h.applied[aiconfig.Help])
	}
}

// NFR-007 : au départ, un modèle en ligne du fichier n'alimente pas la conversation générale.
func TestSeedKeepsAnExternalModelOutOfTheChat(t *testing.T) {
	h := newHarness(t)
	cfg := config.Config{
		Catalog: map[string][]config.Provider{config.RoleLLM: {{Name: "online", BaseURL: onlineURL, Model: "m", ExternalData: true}}},
		Active:  map[string]string{config.RoleLLM: "online"},
	}
	_ = h.svc.Seed(ctx, cfg)
	_ = h.svc.Start(ctx)

	if len(h.applied[aiconfig.Understanding]) != 1 || len(h.applied[aiconfig.Chat]) != 0 {
		t.Fatalf("chaînes : %v", h.applied)
	}
}

func TestMemoryRespectsTheRepositoryContract(t *testing.T) {
	aitest.RunRepositoryContract(t, func(*testing.T) aiconfig.Repository { return aiconfig.NewMemory() })
}

// FR-042 : un modèle garde sa date d'ajout quand on le modifie ; les plus récents s'affichent en premier côté écran.
func TestAModelKeepsItsAddedDateWhenEdited(t *testing.T) {
	h := newHarness(t)
	provider := h.provider(t, "local", localURL, false, "")
	added := h.clock
	id := h.model(t, provider, "gemma4:e2b", aiconfig.KindText)

	h.clock = h.clock.Add(48 * time.Hour)
	if _, err := h.svc.SaveModel(ctx, aiconfig.ModelInput{ID: id, ProviderID: provider, Name: "gemma4:e2b",
		Kind: aiconfig.KindText, ReasoningEffort: "none"}, "admin"); err != nil {
		t.Fatal(err)
	}

	view, _ := h.svc.View(ctx)
	if got := view.Providers[0].Models[0].CreatedAt; got == nil || !got.Equal(added) {
		t.Fatalf("date d'ajout %v, voulu %v", got, added)
	}
}
