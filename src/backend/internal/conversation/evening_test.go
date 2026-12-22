package conversation

import (
	"context"
	"testing"

	"mamancompta/internal/profile"
)

// withProfiles branche un stockage de profils sur le moteur du test.
func withProfiles(t *testing.T) (*harness, *profile.Memory) {
	t.Helper()
	store := profile.NewMemory()
	h := newHarness(t)
	h.engine.UseProfiles(store)
	h.say("bonjour")
	h.say("oui, je suis d'accord")
	return h, store
}

func current(t *testing.T, store *profile.Memory) profile.Profile {
	t.Helper()
	got, ok, err := store.Get(context.Background(), "m1")
	if err != nil || !ok {
		t.Fatalf("profil absent : %v", err)
	}
	return got
}

// FR-032, FR-018 : le profil naît avec le consentement, bilan actif à 19 h.
func TestConsentCreatesTheProfile(t *testing.T) {
	_, store := withProfiles(t)
	if got := current(t, store); !got.DigestEnabled || got.DigestHour != profile.DefaultDigestHour {
		t.Fatalf("profil : %+v", got)
	}
}

// FR-018 : sans consentement, pas de profil.
func TestNoProfileWithoutConsent(t *testing.T) {
	store := profile.NewMemory()
	h := newHarness(t)
	h.engine.UseProfiles(store)
	h.say("bonjour")
	if all, _ := store.List(context.Background()); len(all) != 0 {
		t.Fatalf("profils : %+v", all)
	}
}

// FR-032 : le bilan à la demande dit ce qui est confirmé.
func TestDigestOnDemand(t *testing.T) {
	h, _ := withProfiles(t)
	h.say("j'ai vendu pour 65 000 de riz")
	h.say("oui")
	h.say("j'ai acheté pour 40 000 de riz")
	h.say("oui")
	h.expect("faites-moi le bilan de ce soir", "vendu 65 000 francs", "dépensé 40 000 francs", "environ 25 000 francs")
}

func TestDigestOnDemandWithNothingNoted(t *testing.T) {
	h, _ := withProfiles(t)
	h.expect("bilan du soir", "ni vente ni dépense")
}

// FR-007 : une vente en attente n'est pas comptée, et le bilan le rappelle sans la perdre.
func TestDigestRemindsAWaitingSaleAndKeepsIt(t *testing.T) {
	h, _ := withProfiles(t)
	h.say("j'ai vendu pour 30 000 de riz")
	h.say("oui")
	h.say("j'ai vendu pour 20 000 de poisson")
	h.expect("bilan du soir", "vendu 30 000 francs", "attend votre confirmation")
	h.say("oui")
	if len(h.journal()) != 2 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

// Le bilan du mois reste le bilan du mois.
func TestMonthlyBalanceIsUnchanged(t *testing.T) {
	h, _ := withProfiles(t)
	h.expect("faites-moi le bilan", "mois")
}

// FR-032, FR-018 : arrêt avec confirmation, bilan toujours possible à la demande.
func TestStoppingTheDigestNeedsConfirmation(t *testing.T) {
	h, store := withProfiles(t)
	h.expect("arrêtez le bilan du soir", "arrête le bilan du soir")
	h.expect("non", "rien noté")
	if !current(t, store).DigestEnabled {
		t.Fatal("arrêté sans accord")
	}
	h.say("arrêtez le bilan du soir")
	h.expect("oui", "plus de bilan")
	if current(t, store).DigestEnabled {
		t.Fatal("toujours actif")
	}
	h.expect("bilan du soir", "ni vente ni dépense")
}

func TestResumingTheDigest(t *testing.T) {
	h, store := withProfiles(t)
	h.say("arrêtez le bilan du soir")
	h.say("oui")
	h.expect("reprenez le bilan du soir", "chaque soir")
	if !current(t, store).DigestEnabled {
		t.Fatal("pas repris")
	}
}

func TestChangingTheDigestHour(t *testing.T) {
	h, store := withProfiles(t)
	h.expect("envoyez le bilan du soir à 20 heures", "20 heures", "C'est bien ça")
	if current(t, store).DigestHour != profile.DefaultDigestHour {
		t.Fatal("heure changée avant confirmation")
	}
	h.expect("oui", "20 heures")
	if current(t, store).DigestHour != 20 {
		t.Fatalf("profil : %+v", current(t, store))
	}
}

func TestAnImpossibleHourIsRefused(t *testing.T) {
	h, store := withProfiles(t)
	h.expect("envoyez le bilan du soir à 25 heures", "répéter")
	if current(t, store).DigestHour != profile.DefaultDigestHour {
		t.Fatal("heure changée")
	}
}

// Un montant dit à la place d'un oui ne change pas l'heure calculée.
func TestTheHourCannotBeCorrectedByAnAmount(t *testing.T) {
	h, store := withProfiles(t)
	h.say("envoyez le bilan du soir à 20 heures")
	h.expect("non, 21 heures", "répéter")
	h.say("oui")
	if current(t, store).DigestHour != 20 {
		t.Fatalf("profil : %+v", current(t, store))
	}
}

// FR-019 : l'effacement retire aussi le profil.
func TestErasureRemovesTheProfile(t *testing.T) {
	h, store := withProfiles(t)
	h.say("effacez mes données")
	h.say("oui")
	if _, ok, _ := store.Get(context.Background(), "m1"); ok {
		t.Fatal("profil conservé")
	}
}

// Sans profils branchés, les commandes le disent plutôt que de se taire.
func TestDigestCommandsWithoutProfilesSaySo(t *testing.T) {
	h := consented(t)
	h.expect("arrêtez le bilan du soir", "pas disponible")
}

// Le service d'envoi lit le bilan par la même voie que la commerçante.
func TestEngineDigestForTheScheduler(t *testing.T) {
	h, _ := withProfiles(t)
	h.say("j'ai vendu pour 65 000 de riz")
	h.say("oui")
	text, err := h.engine.Digest(context.Background(), "m1")
	if err != nil || !contains(text, "vendu 65 000 francs") {
		t.Fatalf("%q, %v", text, err)
	}
	if _, ok := h.engine.ConsentOf("m1"); !ok {
		t.Fatal("consentement perdu")
	}
}
