package entries

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sampleEntry(id, merchant string) Entry {
	return Entry{
		Draft:      Draft{MerchantID: merchant, Kind: Sale, Amount: 5000, Label: "riz", Author: merchant},
		ID:         id,
		RecordedAt: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
	}
}

func openAt(t *testing.T, path string) *FileRepository {
	t.Helper()
	repo, err := OpenFileRepository(path)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

// FR-009 : le journal survit à un redémarrage.
func TestFileRepositoryKeepsEntriesAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	ctx := context.Background()
	first := openAt(t, path)
	if err := first.Append(ctx, sampleEntry("1", "m1")); err != nil {
		t.Fatal(err)
	}
	got, err := openAt(t, path).List(ctx, "m1")
	if err != nil || len(got) != 1 || got[0] != sampleEntry("1", "m1") {
		t.Fatalf("après redémarrage : %+v, %v", got, err)
	}
}

// FR-019 : l'effacement vaut aussi pour le fichier, et seulement pour la bonne commerçante.
func TestFileRepositoryErasesOneMerchantOnDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	ctx := context.Background()
	repo := openAt(t, path)
	for _, e := range []Entry{sampleEntry("1", "m1"), sampleEntry("2", "m2")} {
		if err := repo.Append(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}
	reopened := openAt(t, path)
	if own, _ := reopened.List(ctx, "m1"); len(own) != 0 {
		t.Fatalf("écritures effacées encore lues : %+v", own)
	}
	if other, _ := reopened.List(ctx, "m2"); len(other) != 1 {
		t.Fatalf("l'autre commerçante a perdu ses écritures : %+v", other)
	}
}

// Un fichier abîmé arrête le démarrage : on ne compte jamais sur un journal tronqué.
func TestFileRepositoryRefusesACorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	if err := os.WriteFile(path, []byte("{pas du json}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenFileRepository(path); err == nil {
		t.Fatal("un fichier corrompu doit être refusé")
	}
}

// NFR-007 : le journal contient des données de commerce, lisible par le seul propriétaire.
func TestFileRepositoryIsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	repo := openAt(t, path)
	if err := repo.Append(context.Background(), sampleEntry("1", "m1")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("droits trop larges : %v", info.Mode().Perm())
	}
}

func TestFileRepositoryStartsEmptyWithoutFile(t *testing.T) {
	got, err := openAt(t, filepath.Join(t.TempDir(), "absent.jsonl")).List(context.Background(), "m1")
	if err != nil || len(got) != 0 {
		t.Fatalf("journal neuf : %+v, %v", got, err)
	}
}
