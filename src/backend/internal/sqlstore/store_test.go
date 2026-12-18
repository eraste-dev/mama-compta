package sqlstore

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/entries/entriestest"
)

func openStore(t *testing.T, path string) *Store {
	t.Helper()
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func sale(id, merchant, source string) entries.Entry {
	return entries.Entry{
		Draft: entries.Draft{MerchantID: merchant, Kind: entries.Sale, Amount: 5000, Author: merchant, SourceID: source},
		ID:    id, RecordedAt: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
	}
}

// Le même contrat que les autres adaptateurs (ADR-006, tests de contrat).
func TestSQLiteHonoursTheRepositoryContract(t *testing.T) {
	entriestest.RunRepositoryContract(t, func(t *testing.T) entries.Repository {
		return openStore(t, filepath.Join(t.TempDir(), "maman.db")).Entries()
	})
}

// FR-009 : ce qui est écrit survit à un redémarrage.
func TestSQLiteKeepsEntriesAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "maman.db")
	ctx := context.Background()
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Entries().Append(ctx, sale("e1", "m1", "msg-1")); err != nil {
		t.Fatal(err)
	}
	_ = first.Close()

	got, err := openStore(t, path).Entries().List(ctx, "m1")

	if err != nil || len(got) != 1 || got[0].ID != "e1" {
		t.Fatalf("après redémarrage : %+v, %v", got, err)
	}
}

// ADR-006, garantie 6 : le journal est en ajout seul, imposé par la base.
func TestTheJournalRefusesUpdatesAndDeletes(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "maman.db"))
	if err := store.Entries().Append(context.Background(), sale("e1", "m1", "msg-1")); err != nil {
		t.Fatal(err)
	}
	if err := store.db.Exec("UPDATE entries SET amount = 1").Error; err == nil {
		t.Error("modification acceptée")
	}
	if err := store.db.Exec("DELETE FROM entries").Error; err == nil {
		t.Error("suppression acceptée hors effacement")
	}
}

// ADR-006, garantie 3 : un règlement ne peut viser qu'une écriture qui existe.
func TestASettlementNeedsAnExistingEntry(t *testing.T) {
	repo := openStore(t, filepath.Join(t.TempDir(), "maman.db")).Entries()
	err := repo.AppendSettlement(context.Background(), entries.Settlement{
		ID: "s1", MerchantID: "m1", EntryID: "fantome", Amount: 100,
		RecordedAt: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatal("règlement sans écriture accepté")
	}
}

// ADR-006, garantie 4 : un même message ne produit pas deux écritures.
func TestTheSameMessageCannotBeRecordedTwice(t *testing.T) {
	repo := openStore(t, filepath.Join(t.TempDir(), "maman.db")).Entries()
	ctx := context.Background()
	if err := repo.Append(ctx, sale("e1", "m1", "msg-1")); err != nil {
		t.Fatal(err)
	}
	if err := repo.Append(ctx, sale("e2", "m1", "msg-1")); err == nil {
		t.Fatal("doublon accepté")
	}
}

// ADR-006, garantie 1 : jamais de montant négatif.
func TestANegativeAmountIsRefused(t *testing.T) {
	repo := openStore(t, filepath.Join(t.TempDir(), "maman.db")).Entries()
	negative := sale("e1", "m1", "msg-1")
	negative.Amount = -5
	if err := repo.Append(context.Background(), negative); err == nil {
		t.Fatal("montant négatif accepté")
	}
}
