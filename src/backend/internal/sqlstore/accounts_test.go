package sqlstore

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"mamancompta/internal/account"
	"mamancompta/internal/account/accounttest"
	"mamancompta/internal/entries"
)

// seedMerchants crée les commerçantes m1 et m2 attendues par le contrat.
func seedMerchants(t *testing.T, store *Store) {
	t.Helper()
	for _, id := range []string{"m1", "m2"} {
		if err := store.db.Create(&merchantRow{ID: id, CreatedAt: 1}).Error; err != nil {
			t.Fatal(err)
		}
	}
}

// FR-037 : le même contrat que le dépôt en mémoire.
func TestSQLiteHonoursTheAccountContract(t *testing.T) {
	accounttest.RunRepositoryContract(t, func(t *testing.T) account.Repository {
		store := openStore(t, filepath.Join(t.TempDir(), "maman.db"))
		seedMerchants(t, store)
		return store.Accounts()
	})
}

// FR-037 : un compte pour une commerçante inconnue est refusé par la clé étrangère.
func TestAccountNeedsAnExistingMerchant(t *testing.T) {
	store := newStore(t)
	err := store.Accounts().Create(context.Background(), account.Record{
		MerchantID: "fantome", PhoneCipher: []byte("x"), PhoneHash: "h", PasswordHash: "p", CreatedAt: time.Now(),
	})
	if err == nil {
		t.Fatal("un compte sans commerçante aurait dû être refusé")
	}
}

// FR-019 : effacer ses données efface aussi le compte.
func TestErasingMerchantRemovesTheAccount(t *testing.T) {
	store := newStore(t)
	seedMerchants(t, store)
	ctx := context.Background()
	_ = store.Accounts().Create(ctx, account.Record{
		MerchantID: "m1", PhoneCipher: []byte("x"), PhoneHash: "h", PasswordHash: "p", CreatedAt: time.Now(),
	})
	var repo entries.Repository = store.Entries()
	if err := repo.Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Accounts().ByPhone(ctx, "h"); !errors.Is(err, account.ErrNotFound) {
		t.Fatalf("le compte devait disparaître : %v", err)
	}
}

// Les anciens essais sont purgés à l'ajout d'un nouveau.
func TestOldAttemptsArePurged(t *testing.T) {
	store := newStore(t)
	ctx := context.Background()
	now := time.Now()
	_ = store.Accounts().AddAttempt(ctx, "k", now.Add(-48*time.Hour))
	_ = store.Accounts().AddAttempt(ctx, "k", now)
	var rows int64
	store.db.Model(&attemptRow{}).Count(&rows)
	if rows != 1 {
		t.Fatalf("lignes conservées : %d", rows)
	}
}
