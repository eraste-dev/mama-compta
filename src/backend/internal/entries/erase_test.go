package entries

import (
	"context"
	"strconv"
	"testing"
	"time"
)

// FR-019 : l'effacement d'une commerçante ne touche pas les autres.
func TestEraseOnlyRemovesOneMerchant(t *testing.T) {
	ctx, next := context.Background(), 0
	journal := NewJournal(NewMemoryRepository(), Sources{
		Now:   func() time.Time { return time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC) },
		NewID: func() string { next++; return strconv.Itoa(next) },
	})
	for _, merchant := range []string{"m1", "m2"} {
		draft := Draft{MerchantID: merchant, Author: merchant, Kind: Sale, Amount: 500}
		if _, err := journal.Record(ctx, draft); err != nil {
			t.Fatal(err)
		}
	}
	if err := journal.Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}
	mine, _ := journal.History(ctx, "m1")
	theirs, _ := journal.History(ctx, "m2")
	if len(mine) != 0 || len(theirs) != 1 {
		t.Fatalf("m1=%d m2=%d", len(mine), len(theirs))
	}
}
