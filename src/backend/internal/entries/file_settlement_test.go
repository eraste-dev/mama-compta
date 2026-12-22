package entries

import (
	"context"
	"path/filepath"
	"strconv"
	"testing"
)

func openJournalAt(t *testing.T, path string) *Journal {
	t.Helper()
	repo, err := OpenFileRepository(path)
	if err != nil {
		t.Fatal(err)
	}
	next := 0
	return NewJournal(repo, Sources{
		Now:   newTestJournal().sources.Now,
		NewID: func() string { next++; return "id-" + strconv.Itoa(next) },
	})
}

// FR-034 : crédits et règlements survivent à un redémarrage, sinon le reste dû serait faux.
func TestFileKeepsSettlementsAcrossRestarts(t *testing.T) {
	path, ctx := filepath.Join(t.TempDir(), "journal.jsonl"), context.Background()
	first := openJournalAt(t, path)
	entry, _ := first.Record(ctx, credit("c-1"))
	if _, err := first.Settle(ctx, settle(entry.ID, 15_000, "s-1")); err != nil {
		t.Fatal(err)
	}

	again := openJournalAt(t, path)
	left, err := again.Remaining(ctx, "m1", entry.ID)
	if err != nil || left != 30_000 {
		t.Fatalf("reste après redémarrage : %d %v", left, err)
	}
}

// FR-019 : l'effacement vide aussi le fichier des règlements.
func TestFileEraseRemovesSettlementsOnDisk(t *testing.T) {
	path, ctx := filepath.Join(t.TempDir(), "journal.jsonl"), context.Background()
	first := openJournalAt(t, path)
	entry, _ := first.Record(ctx, credit("c-1"))
	_, _ = first.Settle(ctx, settle(entry.ID, 15_000, "s-1"))
	if err := first.Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}
	again := openJournalAt(t, path)
	if list, _ := again.Settlements(ctx, "m1"); len(list) != 0 {
		t.Fatalf("règlements restants sur le disque : %+v", list)
	}
}
