package sqlstore

import (
	"context"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"mamancompta/internal/conversation"
	"mamancompta/internal/digest"
	"mamancompta/internal/profile"
)

var noon = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

func newStore(t *testing.T) *Store { return openStore(t, filepath.Join(t.TempDir(), "maman.db")) }

// FR-018 : l'accord survit au redémarrage, et le dernier est l'actif.
func TestConsentIsKeptAndTheLatestWins(t *testing.T) {
	path := filepath.Join(t.TempDir(), "maman.db")
	ctx := context.Background()
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = first.Consents().Save(ctx, "m1", conversation.Consent{At: noon, TextVersion: "v1", MessageID: "a"})
	_ = first.Consents().Save(ctx, "m1", conversation.Consent{At: noon.Add(time.Hour), TextVersion: "v2", MessageID: "b"})
	_ = first.Close()

	got, ok, err := openStore(t, path).Consents().Find(ctx, "m1")

	if err != nil || !ok || got.TextVersion != "v2" || !got.At.Equal(noon.Add(time.Hour)) {
		t.Fatalf("accord : %+v %v %v", got, ok, err)
	}
}

func TestNoConsentIsFoundForAStranger(t *testing.T) {
	if _, ok, err := newStore(t).Consents().Find(context.Background(), "inconnue"); ok || err != nil {
		t.Fatalf("trouvé : %v %v", ok, err)
	}
}

// FR-019 : l'effacement retire l'accord, et seulement celui de la bonne commerçante.
func TestErasingRemovesOnlyThatConsent(t *testing.T) {
	consents := newStore(t).Consents()
	ctx := context.Background()
	_ = consents.Save(ctx, "m1", conversation.Consent{At: noon, TextVersion: "v1"})
	_ = consents.Save(ctx, "m2", conversation.Consent{At: noon, TextVersion: "v1"})

	if err := consents.Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}

	_, goneOK, _ := consents.Find(ctx, "m1")
	_, keptOK, _ := consents.Find(ctx, "m2")
	if goneOK || !keptOK {
		t.Fatalf("m1 présent : %v ; m2 présent : %v", goneOK, keptOK)
	}
}

// FR-032 : le profil par défaut est créé une fois et jamais écrasé par un second « Enroll ».
func TestEnrollKeepsAnExistingProfile(t *testing.T) {
	profiles := newStore(t).Profiles()
	ctx := context.Background()
	_, _ = profiles.Enroll(ctx, "m1")
	_ = profiles.Save(ctx, profile.Profile{MerchantID: "m1", DigestEnabled: false, DigestHour: 8})

	got, err := profiles.Enroll(ctx, "m1")

	if err != nil || got.DigestHour != 8 || got.DigestEnabled {
		t.Fatalf("profil écrasé : %+v %v", got, err)
	}
}

func TestAProfileRejectsAnInvalidHour(t *testing.T) {
	profiles := newStore(t).Profiles()
	for _, hour := range []int{-1, 24} {
		if err := profiles.Save(context.Background(), profile.Profile{MerchantID: "m1", DigestHour: hour}); err == nil {
			t.Errorf("heure %d acceptée", hour)
		}
	}
}

func TestProfilesAreListedInOrderAndErased(t *testing.T) {
	profiles := newStore(t).Profiles()
	ctx := context.Background()
	_, _ = profiles.Enroll(ctx, "b")
	_, _ = profiles.Enroll(ctx, "a")

	all, _ := profiles.List(ctx)
	if len(all) != 2 || all[0].MerchantID != "a" {
		t.Fatalf("liste : %+v", all)
	}
	_ = profiles.Erase(ctx, "a")
	if _, ok, _ := profiles.Get(ctx, "a"); ok {
		t.Fatal("profil resté après effacement")
	}
}

// D5 : un bilan par jour. Réservé avant l'envoi, jamais deux fois, y compris après un redémarrage.
func TestADigestIsReservedOnlyOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "maman.db")
	ctx := context.Background()
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	first, _ := Open(path)
	_, _ = first.Profiles().Enroll(ctx, "m1")
	attempt, ok, err := first.Markers().Begin(ctx, "m1", day, noon)
	if err != nil || !ok || attempt != 1 {
		t.Fatalf("première réservation : %d %v %v", attempt, ok, err)
	}
	_ = first.Markers().Finish(ctx, "m1", day, digest.Sent)
	_ = first.Close()

	_, again, err := openStore(t, path).Markers().Begin(ctx, "m1", day, noon.Add(time.Hour))

	if err != nil || again {
		t.Fatalf("un second envoi a été autorisé : %v %v", again, err)
	}
}

func TestAFailedDigestIsRetriedAfterTheDelayThenAbandoned(t *testing.T) {
	store := newStore(t)
	markers, ctx := store.Markers(), context.Background()
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	_, _ = store.Profiles().Enroll(ctx, "m1")
	at := noon
	for want := 1; want <= digest.MaxAttempts; want++ {
		attempt, ok, err := markers.Begin(ctx, "m1", day, at)
		if err != nil || !ok || attempt != want {
			t.Fatalf("essai %d : %d %v %v", want, attempt, ok, err)
		}
		_ = markers.Finish(ctx, "m1", day, digest.Failed)
		if _, ok, _ := markers.Begin(ctx, "m1", day, at.Add(time.Minute)); ok {
			t.Fatal("reprise avant le délai")
		}
		at = at.Add(digest.RetryDelay)
	}
	if _, ok, _ := markers.Begin(ctx, "m1", day, at.Add(time.Hour)); ok {
		t.Fatal("reprise au-delà du nombre d'essais")
	}
}

// ADR-006 : l'identifiant délivré est aléatoire, au bon motif, et reconnu ensuite.
func TestAnIssuedIDIsRecognisedAndUnguessable(t *testing.T) {
	registry := newStore(t).Registry()
	ctx := context.Background()
	first, err := registry.Issue(ctx)
	second, _ := registry.Issue(ctx)
	if err != nil || first == second || !regexp.MustCompile(`^[a-z0-9-]{20,32}$`).MatchString(first) {
		t.Fatalf("identifiants : %q %q %v", first, second, err)
	}
	if ok, _ := registry.Exists(ctx, first); !ok {
		t.Fatal("identifiant délivré non reconnu")
	}
	if ok, _ := registry.Exists(ctx, "devine-1"); ok {
		t.Fatal("identifiant jamais délivré reconnu")
	}
}
