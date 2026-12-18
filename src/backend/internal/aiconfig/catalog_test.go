package aiconfig_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"mamancompta/internal/aiconfig"
	"mamancompta/internal/config"
)

// Chaque type livré doit passer la même validation qu'un fournisseur créé à la main, sinon il propagerait une adresse
// refusée à tous les formulaires. « generic » n'a pas d'adresse : il se remplit à la main.
func TestEveryShippedTypeIsAcceptedByTheServer(t *testing.T) {
	for _, p := range aiconfig.DefaultProviderTypes() {
		if p.ID == "" || p.Label == "" {
			t.Errorf("type incomplet : %+v", p)
		}
		if p.BaseURL == "" {
			continue
		}
		if err := config.CheckProvider("openai_compatible", p.BaseURL, p.ExternalData); err != nil {
			t.Errorf("%s : %v", p.ID, err)
		}
		if p.ExternalData && p.APIKeyEnv == "" {
			t.Errorf("%s : un fournisseur en ligne a besoin d'une variable de clé", p.ID)
		}
	}
}

func TestSeedAddsTypesOnceAndShowsThemInTheView(t *testing.T) {
	h := newHarness(t)
	for i := 0; i < 2; i++ {
		if err := h.svc.Seed(ctx, config.Config{}); err != nil {
			t.Fatal(err)
		}
	}
	view, err := h.svc.View(ctx)
	if err != nil || len(view.Types) != len(aiconfig.DefaultProviderTypes()) || view.Types[0].ID != "ollama" {
		t.Fatalf("types : %+v %v", view.Types, err)
	}
}

func lister(names []string, err error) aiconfig.Lister {
	return func(_ context.Context, _ aiconfig.ProviderRef) ([]string, error) { return names, err }
}

func withLister(t *testing.T, names []string, err error) (*harness, string) {
	h := newHarness(t)
	h.svc = aiconfig.NewService(aiconfig.Deps{Repo: aiconfig.NewMemory(), Getenv: func(k string) string {
		if k == "ONLINE_KEY" {
			return "secret-fictif"
		}
		return ""
	}, List: lister(names, err), Audit: h.audit, Apply: func(aiconfig.Action, []config.Provider) {}})
	id, e := h.svc.SaveProvider(ctx, aiconfig.ProviderInput{Name: "online", Type: "openai_compatible",
		BaseURL: "https://api.example.com/v1", ExternalData: true, APIKeyEnv: "ONLINE_KEY"}, "admin")
	if e != nil {
		t.Fatal(e)
	}
	return h, id
}

func TestAvailableModelsAreCleanedSortedAndDeduplicated(t *testing.T) {
	h, id := withLister(t, []string{"zeta", "alpha", "alpha", "mauvais nom !", " beta ", ""}, nil)
	got, err := h.svc.AvailableModels(ctx, id)
	if err != nil || !slices.Equal(got, []string{"alpha", "beta", "zeta"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestAvailableModelsAreCapped(t *testing.T) {
	many := make([]string, 0, 900)
	for i := 0; i < 900; i++ {
		many = append(many, "m"+string(rune('a'+i%26))+string(rune('a'+i/26%26))+string(rune('a'+i/676)))
	}
	h, id := withLister(t, many, nil)
	if got, _ := h.svc.AvailableModels(ctx, id); len(got) > 500 {
		t.Fatalf("%d noms", len(got))
	}
}

func TestAvailableModelsRefuseAnUnknownProviderAndAFailingOne(t *testing.T) {
	h, id := withLister(t, nil, aiconfig.ErrUnreachable)
	if _, err := h.svc.AvailableModels(ctx, "inconnu"); !errors.Is(err, aiconfig.ErrUnknownProvider) {
		t.Errorf("fournisseur inconnu : %v", err)
	}
	if _, err := h.svc.AvailableModels(ctx, id); !errors.Is(err, aiconfig.ErrUnreachable) {
		t.Errorf("panne : %v", err)
	}
}

func TestAvailableModelsAreUnavailableWithoutALister(t *testing.T) {
	h := newHarness(t)
	id, _ := h.svc.SaveProvider(ctx, aiconfig.ProviderInput{Name: "online", Type: "openai_compatible",
		BaseURL: "https://api.example.com/v1", ExternalData: true, APIKeyEnv: "ONLINE_KEY"}, "admin")
	if _, err := h.svc.AvailableModels(ctx, id); !errors.Is(err, aiconfig.ErrNoList) {
		t.Fatalf("sans lister : %v", err)
	}
}

func TestAvailableModelsNeedTheKeyInTheEnvironment(t *testing.T) {
	h := newHarness(t)
	h.svc = aiconfig.NewService(aiconfig.Deps{Repo: aiconfig.NewMemory(), Getenv: func(string) string { return "" },
		List: lister([]string{"x"}, nil), Audit: h.audit, Apply: func(aiconfig.Action, []config.Provider) {}})
	_, err := h.svc.SaveProvider(ctx, aiconfig.ProviderInput{Name: "online", Type: "openai_compatible",
		BaseURL: "https://api.example.com/v1", ExternalData: true, APIKeyEnv: "ABSENTE"}, "admin")
	if !errors.Is(err, aiconfig.ErrKeyMissing) {
		t.Fatalf("la variable absente est refusée dès l'enregistrement : %v", err)
	}
}
