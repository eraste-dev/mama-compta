package aiconfig_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/aiconfig"
	"mamancompta/internal/config"
	"mamancompta/internal/secretbox"
)

const plainKey = "sk-clef-fictive-0123456789"

// keyed assemble un service avec une clé maître (ou sans) et un « lister » qui note la clé qu'il reçoit.
type keyed struct {
	svc   *aiconfig.Service
	repo  *aiconfig.Memory
	audit *fakeAudit
	seen  *string
}

func newKeyed(t *testing.T, withBox bool) keyed {
	t.Helper()
	k := keyed{repo: aiconfig.NewMemory(), audit: &fakeAudit{}, seen: new(string)}
	deps := aiconfig.Deps{
		Repo: k.repo, Getenv: func(name string) string {
			if name == "ENV_KEY" {
				return "cle-de-l-environnement"
			}
			return ""
		},
		Audit: k.audit, Apply: func(aiconfig.Action, []config.Provider) {},
		List: func(_ context.Context, p aiconfig.ProviderRef) ([]string, error) {
			*k.seen = p.APIKey
			return []string{"m"}, nil
		},
	}
	if withBox {
		box, err := secretbox.New(strings.Repeat("s", 40))
		if err != nil {
			t.Fatal(err)
		}
		deps.Sealer = box
	}
	k.svc = aiconfig.NewService(deps)
	return k
}

func (k keyed) save(t *testing.T, in aiconfig.ProviderInput) (string, error) {
	t.Helper()
	if in.Name == "" {
		in.Name = "online"
	}
	in.Type, in.BaseURL, in.ExternalData = "openai_compatible", "https://api.example.com/v1", true
	return k.svc.SaveProvider(ctx, in, "admin")
}

func (k keyed) view(t *testing.T) aiconfig.ProviderView {
	t.Helper()
	v, err := k.svc.View(ctx)
	if err != nil || len(v.Providers) != 1 {
		t.Fatalf("vue : %+v %v", v, err)
	}
	return v.Providers[0]
}

// NFR-005 : la clé saisie est chiffrée en base, et ne ressort ni dans la vue ni dans le journal d'audit.
func TestAKeyIsStoredSealedAndNeverShown(t *testing.T) {
	k := newKeyed(t, true)
	id, err := k.save(t, aiconfig.ProviderInput{APIKey: plainKey})
	if err != nil {
		t.Fatal(err)
	}
	providers, _ := k.repo.Providers(ctx)
	if providers[0].KeySealed == "" || strings.Contains(providers[0].KeySealed, "clef-fictive") {
		t.Fatalf("la clé n'est pas scellée : %q", providers[0].KeySealed)
	}
	view, _ := k.svc.View(ctx)
	shown, _ := json.Marshal(view)
	if !strings.Contains(string(shown), `"hasKey":true`) || strings.Contains(string(shown), "clef-fictive") {
		t.Fatalf("vue : %s", shown)
	}
	for _, e := range k.audit.events {
		if strings.Contains(e.Target+e.Detail+e.Action, "clef-fictive") {
			t.Fatalf("clé dans le journal : %+v", e)
		}
	}
	if _, err := k.svc.AvailableModels(ctx, id); err != nil || *k.seen != plainKey {
		t.Fatalf("le fournisseur doit recevoir la clé en clair : %q %v", *k.seen, err)
	}
}

func TestWithoutAMasterKeyAKeyIsRefused(t *testing.T) {
	k := newKeyed(t, false)
	if _, err := k.save(t, aiconfig.ProviderInput{APIKey: plainKey}); !errors.Is(err, aiconfig.ErrKeyStorageOff) {
		t.Fatalf("erreur : %v", err)
	}
	if v, _ := k.svc.View(ctx); v.KeyStorage {
		t.Fatal("la vue annonce un stockage possible sans clé maître")
	}
}

func TestAnEmptyKeyFieldKeepsTheStoredKey(t *testing.T) {
	k := newKeyed(t, true)
	id, _ := k.save(t, aiconfig.ProviderInput{APIKey: plainKey})
	if _, err := k.save(t, aiconfig.ProviderInput{ID: id, Name: "online-bis"}); err != nil {
		t.Fatal(err)
	}
	if !k.view(t).HasKey {
		t.Fatal("la clé a disparu")
	}
	if _, _ = k.svc.AvailableModels(ctx, id); *k.seen != plainKey {
		t.Fatalf("clé reçue : %q", *k.seen)
	}
}

func TestANewKeyReplacesTheOldOneAndClearingRemovesIt(t *testing.T) {
	k := newKeyed(t, true)
	id, _ := k.save(t, aiconfig.ProviderInput{APIKey: plainKey})
	if _, err := k.save(t, aiconfig.ProviderInput{ID: id, APIKey: "sk-autre-clef-9876543210"}); err != nil {
		t.Fatal(err)
	}
	_, _ = k.svc.AvailableModels(ctx, id)
	if *k.seen != "sk-autre-clef-9876543210" {
		t.Fatalf("clé reçue : %q", *k.seen)
	}
	if _, err := k.save(t, aiconfig.ProviderInput{ID: id, ClearKey: true}); err != nil {
		t.Fatal(err)
	}
	if k.view(t).HasKey {
		t.Fatal("la clé n'a pas été retirée")
	}
}

// Changer la clé change ce qui est appelé : les tests des modèles de ce fournisseur sont à refaire.
func TestChangingTheKeyResetsTheModelTests(t *testing.T) {
	k := newKeyed(t, true)
	id, _ := k.save(t, aiconfig.ProviderInput{APIKey: plainKey})
	mid, err := k.svc.SaveModel(ctx, aiconfig.ModelInput{ProviderID: id, Name: "m", Kind: aiconfig.KindText}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := k.repo.MarkTested(ctx, mid, ctxNow(), 12); err != nil {
		t.Fatal(err)
	}
	if _, err := k.save(t, aiconfig.ProviderInput{ID: id, APIKey: "sk-autre-clef-9876543210"}); err != nil {
		t.Fatal(err)
	}
	models, _ := k.repo.Models(ctx)
	if !models[0].TestedAt.IsZero() {
		t.Fatal("le test aurait dû être remis à zéro")
	}
}

func TestABadlyShapedKeyIsRefused(t *testing.T) {
	k := newKeyed(t, true)
	for _, bad := range []string{"avec espace", "ligne\nsuivante", "tab\t", strings.Repeat("x", 600)} {
		if _, err := k.save(t, aiconfig.ProviderInput{APIKey: bad}); !errors.Is(err, aiconfig.ErrInvalidSetting) {
			t.Errorf("%q : %v", bad[:min(len(bad), 12)], err)
		}
	}
}

// Une variable d'environnement reste possible quand aucune clé n'est saisie.
func TestTheEnvironmentVariableStillWorksWithoutAStoredKey(t *testing.T) {
	k := newKeyed(t, true)
	id, err := k.save(t, aiconfig.ProviderInput{APIKeyEnv: "ENV_KEY"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = k.svc.AvailableModels(ctx, id)
	if *k.seen != "cle-de-l-environnement" || k.view(t).HasKey {
		t.Fatalf("clé reçue : %q", *k.seen)
	}
}

// ctxNow : le service juge un test « récent » selon l'horloge réelle ; une date fixe fait échouer le test le lendemain.
func ctxNow() time.Time { return time.Now() }

// Une clé saisie suffit pour ajouter le modèle à une action, même si la variable d'environnement prévue est vide.
func TestASavedKeyLetsTheModelJoinAnAction(t *testing.T) {
	k := newKeyed(t, true)
	id, err := k.save(t, aiconfig.ProviderInput{APIKey: plainKey, APIKeyEnv: "VARIABLE_VIDE"})
	if err != nil {
		t.Fatal(err)
	}
	mid, _ := k.svc.SaveModel(ctx, aiconfig.ModelInput{ProviderID: id, Name: "m", Kind: aiconfig.KindText}, "admin")
	if err := k.repo.MarkTested(ctx, mid, ctxNow(), 12); err != nil {
		t.Fatal(err)
	}
	req := aiconfig.ChainRequest{Action: aiconfig.Understanding, ModelIDs: []string{mid}, AcceptsExternalData: true}
	if err := k.svc.SetChain(ctx, req, "admin"); err != nil {
		t.Fatalf("clé saisie refusée : %v", err)
	}
}
