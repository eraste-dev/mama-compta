package profile

import (
	"context"
	"errors"
	"testing"
)

// FR-032 : un profil neuf reçoit le bilan à 19 h.
func TestNewProfileHasTheDefaultDigest(t *testing.T) {
	store := NewMemory()
	got, err := store.Enroll(context.Background(), "m1")
	if err != nil || got.MerchantID != "m1" || !got.DigestEnabled || got.DigestHour != DefaultDigestHour {
		t.Fatalf("profil : %+v, %v", got, err)
	}
}

// Une seconde inscription ne remet pas à zéro les choix déjà faits.
func TestEnrollingTwiceKeepsTheChoices(t *testing.T) {
	store := NewMemory()
	ctx := context.Background()
	first, _ := store.Enroll(ctx, "m1")
	first.DigestEnabled, first.DigestHour = false, 20
	if err := store.Save(ctx, first); err != nil {
		t.Fatal(err)
	}
	again, _ := store.Enroll(ctx, "m1")
	if again.DigestEnabled || again.DigestHour != 20 {
		t.Fatalf("profil : %+v", again)
	}
}

func TestGetReportsAnUnknownProfile(t *testing.T) {
	if _, ok, err := NewMemory().Get(context.Background(), "inconnu"); ok || err != nil {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestSaveRefusesAnInvalidHour(t *testing.T) {
	store := NewMemory()
	for _, hour := range []int{-1, 24} {
		err := store.Save(context.Background(), Profile{MerchantID: "m1", DigestHour: hour})
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("heure %d : %v", hour, err)
		}
	}
	if err := store.Save(context.Background(), Profile{DigestHour: 19}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("sans identifiant : %v", err)
	}
}

// FR-019 : l'effacement retire le profil.
func TestEraseRemovesTheProfile(t *testing.T) {
	store := NewMemory()
	ctx := context.Background()
	_, _ = store.Enroll(ctx, "m1")
	_, _ = store.Enroll(ctx, "m2")
	if err := store.Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}
	all, _ := store.List(ctx)
	if len(all) != 1 || all[0].MerchantID != "m2" {
		t.Fatalf("profils : %+v", all)
	}
}

func TestListIsSortedByMerchant(t *testing.T) {
	store := NewMemory()
	ctx := context.Background()
	for _, id := range []string{"b", "a", "c"} {
		_, _ = store.Enroll(ctx, id)
	}
	all, _ := store.List(ctx)
	if all[0].MerchantID != "a" || all[2].MerchantID != "c" {
		t.Fatalf("ordre : %+v", all)
	}
}
