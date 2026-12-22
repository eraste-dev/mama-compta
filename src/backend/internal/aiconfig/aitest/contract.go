// Package aitest fournit le contrat que tout dépôt de configuration d'IA doit respecter.
package aitest

import (
	"context"
	"testing"
	"time"

	"mamancompta/internal/aiconfig"
)

// RunRepositoryContract vérifie un dépôt (FR-042, FR-043). Chaque sous-test reçoit un dépôt neuf.
func RunRepositoryContract(t *testing.T, fresh func(t *testing.T) aiconfig.Repository) {
	t.Helper()
	ctx := context.Background()
	at := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	seed := func(t *testing.T, repo aiconfig.Repository) {
		t.Helper()
		must(t, repo.SaveProvider(ctx, aiconfig.Provider{ID: "p1", Name: "local", Type: "openai_compatible", BaseURL: "http://localhost:11434/v1"}))
		must(t, repo.SaveModel(ctx, aiconfig.Model{ID: "m1", ProviderID: "p1", Name: "qwen3.5:4b", Kind: aiconfig.KindText}))
		must(t, repo.SaveModel(ctx, aiconfig.Model{ID: "m2", ProviderID: "p1", Name: "autre", Kind: aiconfig.KindText}))
	}

	t.Run("les types de fournisseurs ne s'ajoutent que s'ils manquent, sans jamais être écrasés", func(t *testing.T) {
		repo := fresh(t)
		must(t, repo.AddMissingProviderTypes(ctx, []aiconfig.ProviderType{{ID: "a", Label: "A", BaseURL: "http://a/v1", Position: 0}, {ID: "b", Label: "B", Position: 1}}))
		must(t, repo.AddMissingProviderTypes(ctx, []aiconfig.ProviderType{{ID: "a", Label: "CHANGÉ", Position: 5}, {ID: "c", Label: "C", Position: 2}}))
		got, _ := repo.ProviderTypes(ctx)
		if len(got) != 3 || got[0].ID != "a" || got[0].Label != "A" || got[0].BaseURL != "http://a/v1" || got[2].ID != "c" {
			t.Fatalf("types : %+v", got)
		}
	})

	t.Run("la clé scellée survit à la modification du fournisseur, se remplace et se retire", func(t *testing.T) {
		repo := fresh(t)
		seed(t, repo)
		must(t, repo.SetProviderKey(ctx, "p1", "v1:scelle-un"))
		must(t, repo.SaveProvider(ctx, aiconfig.Provider{ID: "p1", Name: "local", Type: "openai_compatible", BaseURL: "http://localhost:9/v1"}))
		got, _ := repo.Providers(ctx)
		if got[0].KeySealed != "v1:scelle-un" || got[0].BaseURL != "http://localhost:9/v1" {
			t.Fatalf("après modification : %+v", got[0])
		}
		must(t, repo.SetProviderKey(ctx, "p1", "v1:scelle-deux"))
		must(t, repo.SetProviderKey(ctx, "p1", ""))
		got, _ = repo.Providers(ctx)
		if got[0].KeySealed != "" {
			t.Fatalf("clé non retirée : %q", got[0].KeySealed)
		}
	})

	t.Run("un fournisseur et ses modèles sont relus tels quels", func(t *testing.T) {
		repo := fresh(t)
		seed(t, repo)
		must(t, repo.MarkTested(ctx, "m1", at, 42))
		providers, _ := repo.Providers(ctx)
		models, _ := repo.Models(ctx)
		if len(providers) != 1 || providers[0].Name != "local" || len(models) != 2 {
			t.Fatalf("lus : %+v %+v", providers, models)
		}
		for _, m := range models {
			if m.ID == "m1" && (!m.TestedAt.Equal(at) || m.LatencyMs != 42) {
				t.Fatalf("test perdu : %+v", m)
			}
		}
	})
	t.Run("la date d'ajout d'un modèle est relue telle quelle", func(t *testing.T) {
		repo := fresh(t)
		seed(t, repo)
		added := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
		must(t, repo.SaveModel(ctx, aiconfig.Model{ID: "m3", ProviderID: "p1", Name: "récent", Kind: aiconfig.KindText, CreatedAt: added}))
		models, _ := repo.Models(ctx)
		for _, m := range models {
			switch m.ID {
			case "m3":
				if !m.CreatedAt.Equal(added) {
					t.Fatalf("date relue %v, voulu %v", m.CreatedAt, added)
				}
			case "m1":
				if !m.CreatedAt.IsZero() {
					t.Fatalf("un modèle sans date doit la garder nulle : %v", m.CreatedAt)
				}
			}
		}
	})
	t.Run("modifier ne crée pas de doublon", func(t *testing.T) {
		repo := fresh(t)
		seed(t, repo)
		must(t, repo.SaveProvider(ctx, aiconfig.Provider{ID: "p1", Name: "local", Type: "openai_compatible", BaseURL: "http://localhost:9/v1", ExternalData: false}))
		providers, _ := repo.Providers(ctx)
		if len(providers) != 1 || providers[0].BaseURL != "http://localhost:9/v1" {
			t.Fatalf("lus : %+v", providers)
		}
	})
	t.Run("la remise à zéro des tests vise un fournisseur", func(t *testing.T) {
		repo := fresh(t)
		seed(t, repo)
		must(t, repo.MarkTested(ctx, "m1", at, 42))
		must(t, repo.ResetTests(ctx, "p1"))
		for _, m := range mustModels(t, repo) {
			if !m.TestedAt.IsZero() {
				t.Fatalf("test restant : %+v", m)
			}
		}
	})
	t.Run("la liste d'une action garde l'ordre et se remplace d'un coup", func(t *testing.T) {
		repo := fresh(t)
		seed(t, repo)
		must(t, repo.SetChain(ctx, aiconfig.Understanding, []string{"m2", "m1"}))
		ids, _ := repo.Chain(ctx, aiconfig.Understanding)
		if len(ids) != 2 || ids[0] != "m2" || ids[1] != "m1" {
			t.Fatalf("liste : %v", ids)
		}
		must(t, repo.SetChain(ctx, aiconfig.Understanding, []string{"m1"}))
		if ids, _ = repo.Chain(ctx, aiconfig.Understanding); len(ids) != 1 || ids[0] != "m1" {
			t.Fatalf("liste remplacée : %v", ids)
		}
		other, _ := repo.Chain(ctx, aiconfig.Chat)
		if len(other) != 0 {
			t.Fatalf("une autre action est touchée : %v", other)
		}
	})
	t.Run("retirer un fournisseur retire ses modèles", func(t *testing.T) {
		repo := fresh(t)
		seed(t, repo)
		must(t, repo.DeleteProvider(ctx, "p1"))
		if models := mustModels(t, repo); len(models) != 0 {
			t.Fatalf("modèles restants : %+v", models)
		}
	})
}

func mustModels(t *testing.T, repo aiconfig.Repository) []aiconfig.Model {
	t.Helper()
	models, err := repo.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return models
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
