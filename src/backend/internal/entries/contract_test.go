package entries_test

import (
	"path/filepath"
	"testing"

	"mamancompta/internal/entries"
	"mamancompta/internal/entries/entriestest"
)

// Les deux adaptateurs historiques respectent le contrat du port (ADR-006).
func TestMemoryRepositoryHonoursTheContract(t *testing.T) {
	entriestest.RunRepositoryContract(t, func(*testing.T) entries.Repository {
		return entries.NewMemoryRepository()
	})
}

func TestFileRepositoryHonoursTheContract(t *testing.T) {
	entriestest.RunRepositoryContract(t, func(t *testing.T) entries.Repository {
		repo, err := entries.OpenFileRepository(filepath.Join(t.TempDir(), "journal.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		return repo
	})
}
