package accounttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"mamancompta/internal/account"
)

// Factory crée un dépôt neuf dont les commerçantes "m1" et "m2" existent déjà.
type Factory func(t *testing.T) account.Repository

// RunRepositoryContract vérifie qu'un dépôt tient les promesses de account.Repository.
func RunRepositoryContract(t *testing.T, factory Factory) {
	t.Helper()
	ctx := context.Background()
	record := func(merchant, phone string) account.Record {
		return account.Record{
			MerchantID: merchant, PhoneCipher: []byte("chiffré-" + merchant), PhoneHash: phone,
			PasswordHash: "hash", CreatedAt: time.Unix(1_700_000_000, 0).UTC(),
		}
	}
	t.Run("crée puis retrouve par empreinte", func(t *testing.T) {
		repo := factory(t)
		if err := repo.Create(ctx, record("m1", "p1")); err != nil {
			t.Fatal(err)
		}
		got, err := repo.ByPhone(ctx, "p1")
		if err != nil || got.MerchantID != "m1" || string(got.PhoneCipher) != "chiffré-m1" || got.Blocked {
			t.Fatalf("lu : %+v, %v", got, err)
		}
	})
	t.Run("un numéro ne sert qu'une fois", func(t *testing.T) {
		repo := factory(t)
		_ = repo.Create(ctx, record("m1", "p1"))
		if err := repo.Create(ctx, record("m2", "p1")); !errors.Is(err, account.ErrTaken) {
			t.Fatalf("erreur : %v", err)
		}
	})
	t.Run("une commerçante n'a qu'un compte", func(t *testing.T) {
		repo := factory(t)
		_ = repo.Create(ctx, record("m1", "p1"))
		if err := repo.Create(ctx, record("m1", "p2")); !errors.Is(err, account.ErrHasAccount) {
			t.Fatalf("erreur : %v", err)
		}
	})
	t.Run("numéro inconnu", func(t *testing.T) {
		if _, err := factory(t).ByPhone(ctx, "absent"); !errors.Is(err, account.ErrNotFound) {
			t.Fatalf("erreur : %v", err)
		}
	})
	t.Run("bloque et débloque", func(t *testing.T) {
		repo := factory(t)
		_ = repo.Create(ctx, record("m1", "p1"))
		if err := repo.SetBlocked(ctx, "m1", true); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.ByPhone(ctx, "p1")
		if !got.Blocked {
			t.Fatal("devait être bloqué")
		}
		if err := repo.SetBlocked(ctx, "m2", true); !errors.Is(err, account.ErrNotFound) {
			t.Fatalf("sans compte : %v", err)
		}
	})
	t.Run("liste du plus ancien au plus récent", func(t *testing.T) {
		repo := factory(t)
		_ = repo.Create(ctx, record("m1", "p1"))
		_ = repo.Create(ctx, record("m2", "p2"))
		all, err := repo.List(ctx)
		if err != nil || len(all) != 2 || all[0].MerchantID != "m1" {
			t.Fatalf("liste : %+v, %v", all, err)
		}
	})
	t.Run("compte les essais de la fenêtre seulement", func(t *testing.T) {
		repo := factory(t)
		now := time.Unix(1_700_000_000, 0).UTC()
		_ = repo.AddAttempt(ctx, "k", now.Add(-time.Hour))
		_ = repo.AddAttempt(ctx, "k", now)
		_ = repo.AddAttempt(ctx, "autre", now)
		if n, err := repo.CountAttempts(ctx, "k", now.Add(-time.Minute)); err != nil || n != 1 {
			t.Fatalf("essais : %d, %v", n, err)
		}
	})
}
