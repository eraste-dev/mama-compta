package entries

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"
)

func newTestJournal() *Journal {
	next := 0
	return NewJournal(NewMemoryRepository(), Sources{
		Now:   func() time.Time { return time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC) },
		NewID: func() string { next++; return strconv.Itoa(next) },
	})
}

func sale(source string) Draft {
	return Draft{MerchantID: "m1", Kind: Sale, Amount: 57_000, Label: "riz", SourceID: source, Author: "m1"}
}

func active(t *testing.T, j *Journal) []Entry {
	t.Helper()
	list, err := j.Active(context.Background(), "m1")
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestRecordIsIdempotentPerSourceMessage(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	first, err := j.Record(ctx, sale("msg-1"))
	second, errAgain := j.Record(ctx, sale("msg-1"))
	if err != nil || errAgain != nil || first.ID != second.ID || len(active(t, j)) != 1 {
		t.Fatalf("doublon : %v %v %q %q", err, errAgain, first.ID, second.ID)
	}
}

func TestRecordRejectsInvalidDrafts(t *testing.T) {
	invalid := []Draft{
		{Kind: Sale, Amount: 10, Author: "a"},
		{MerchantID: "m1", Amount: 10, Author: "a"},
		{MerchantID: "m1", Kind: Sale, Author: "a"},
		{MerchantID: "m1", Kind: Sale, Amount: -5, Author: "a"},
		{MerchantID: "m1", Kind: Sale, Amount: 10},
	}
	for _, draft := range invalid {
		if _, err := newTestJournal().Record(context.Background(), draft); !errors.Is(err, ErrInvalidDraft) {
			t.Errorf("Record(%+v) : erreur %v", draft, err)
		}
	}
}

func TestCorrectKeepsHistory(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	old, _ := j.Record(ctx, sale("msg-1"))
	fixed, err := j.Correct(ctx, Change{MerchantID: "m1", EntryID: old.ID, Author: "coach"}, 75_000)
	if err != nil || fixed.Replaces != old.ID || fixed.Author != "coach" {
		t.Fatalf("correction : %+v %v", fixed, err)
	}
	history, _ := j.History(ctx, "m1")
	if len(history) != 2 || history[0].Amount != 57_000 || active(t, j)[0].Amount != 75_000 {
		t.Fatalf("historique : %+v", history)
	}
}

func TestCancelRemovesFromActiveOnly(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	old, _ := j.Record(ctx, sale("msg-1"))
	if _, err := j.Cancel(ctx, Change{MerchantID: "m1", EntryID: old.ID, Author: "m1"}); err != nil {
		t.Fatal(err)
	}
	history, _ := j.History(ctx, "m1")
	if len(active(t, j)) != 0 || len(history) != 2 {
		t.Fatalf("annulation : %+v", history)
	}
}

func TestChangeRefusesUnknownForeignOrSupersededEntry(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	old, _ := j.Record(ctx, sale("msg-1"))
	foreign := Change{MerchantID: "m2", EntryID: old.ID, Author: "m2"}
	if _, err := j.Cancel(ctx, foreign); !errors.Is(err, ErrNotActive) {
		t.Fatalf("écriture d'autrui : %v", err)
	}
	own := Change{MerchantID: "m1", EntryID: old.ID, Author: "m1"}
	_, _ = j.Cancel(ctx, own)
	if _, err := j.Correct(ctx, own, 10); !errors.Is(err, ErrNotActive) {
		t.Fatalf("écriture déjà annulée : %v", err)
	}
}
