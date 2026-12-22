package entries

import (
	"context"
	"errors"
	"testing"
	"time"
)

func credit(source string) Draft {
	draft := sale(source)
	draft.Amount, draft.Payment = 45_000, Pending
	return draft
}

func settle(entryID string, amount Amount, source string) SettleRequest {
	return SettleRequest{MerchantID: "m1", EntryID: entryID, Amount: amount, Author: "m1", SourceID: source}
}

func remaining(t *testing.T, j *Journal, entryID string) Amount {
	t.Helper()
	left, err := j.Remaining(context.Background(), "m1", entryID)
	if err != nil {
		t.Fatal(err)
	}
	return left
}

// FR-034 : un règlement partiel laisse un reste ; un règlement complet le solde.
func TestSettleReducesWhatIsLeft(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	if _, err := j.Settle(ctx, settle(entry.ID, 15_000, "s-1")); err != nil {
		t.Fatal(err)
	}
	if got := remaining(t, j, entry.ID); got != 30_000 {
		t.Fatalf("reste après 15 000 : %d", got)
	}
	if _, err := j.Settle(ctx, settle(entry.ID, 30_000, "s-2")); err != nil || remaining(t, j, entry.ID) != 0 {
		t.Fatalf("règlement du solde : %v", err)
	}
}

// FR-034 : un règlement ne dépasse jamais ce qui reste.
func TestSettleRefusesMoreThanWhatIsLeft(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	_, _ = j.Settle(ctx, settle(entry.ID, 40_000, "s-1"))
	_, err := j.Settle(ctx, settle(entry.ID, 20_000, "s-2"))
	if !errors.Is(err, ErrExceedsRemaining) || remaining(t, j, entry.ID) != 5_000 {
		t.Fatalf("dépassement : %v", err)
	}
}

func TestSettleRefusesInvalidAmounts(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	for _, amount := range []Amount{0, -5} {
		if _, err := j.Settle(ctx, settle(entry.ID, amount, "s-1")); !errors.Is(err, ErrInvalidDraft) {
			t.Errorf("montant %d : %v", amount, err)
		}
	}
}

// FR-034 : on ne règle que ce qui est à crédit.
func TestSettleRefusesAnOperationAlreadyPaid(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, sale("p-1"))
	if _, err := j.Settle(ctx, settle(entry.ID, 100, "s-1")); !errors.Is(err, ErrNotPending) {
		t.Fatalf("opération réglée : %v", err)
	}
}

// NFR-005 : le crédit d'une commerçante ne se règle jamais depuis un autre compte.
func TestSettleRefusesAnotherMerchantsEntry(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	request := settle(entry.ID, 100, "s-1")
	request.MerchantID = "m2"
	if _, err := j.Settle(ctx, request); !errors.Is(err, ErrNotActive) {
		t.Fatalf("autre compte : %v", err)
	}
}

func TestSettleIsIdempotentPerSourceMessage(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	first, _ := j.Settle(ctx, settle(entry.ID, 10_000, "s-1"))
	second, err := j.Settle(ctx, settle(entry.ID, 10_000, "s-1"))
	if err != nil || first.ID != second.ID || remaining(t, j, entry.ID) != 35_000 {
		t.Fatalf("doublon : %v %q %q", err, first.ID, second.ID)
	}
}

// FR-033, D2 : le règlement porte sa propre date, jamais future, jamais avant la vente.
func TestSettleDates(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	draft := credit("c-1")
	draft.OccurredOn = time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	entry, _ := j.Record(ctx, draft)

	paid, err := j.Settle(ctx, settle(entry.ID, 1_000, "s-1"))
	if err != nil || !paid.OccurredOn.Equal(today) {
		t.Fatalf("date par défaut : %v %v", paid.OccurredOn, err)
	}
	future := settle(entry.ID, 1_000, "s-2")
	future.OccurredOn = today.AddDate(0, 0, 1)
	if _, err := j.Settle(ctx, future); !errors.Is(err, ErrFutureDate) {
		t.Errorf("date future : %v", err)
	}
	early := settle(entry.ID, 1_000, "s-3")
	early.OccurredOn = draft.OccurredOn.AddDate(0, 0, -1)
	if _, err := j.Settle(ctx, early); !errors.Is(err, ErrInvalidDraft) {
		t.Errorf("avant la vente : %v", err)
	}
}

// NFR-010 : un crédit déjà en partie réglé ne se corrige ni ne s'annule sans défaire d'abord le règlement.
func TestEntryWithSettlementsCannotBeCancelledOrCorrected(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	_, _ = j.Settle(ctx, settle(entry.ID, 15_000, "s-1"))
	change := Change{MerchantID: "m1", EntryID: entry.ID, Author: "m1"}
	if _, err := j.Cancel(ctx, change); !errors.Is(err, ErrHasSettlements) {
		t.Errorf("annulation : %v", err)
	}
	if _, err := j.Correct(ctx, change, 50_000); !errors.Is(err, ErrHasSettlements) {
		t.Errorf("correction : %v", err)
	}
}

// FR-008, FR-034 : annuler un règlement rétablit le reste, sans rien effacer.
func TestCancelSettlementRestoresWhatIsLeft(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	paid, _ := j.Settle(ctx, settle(entry.ID, 15_000, "s-1"))

	_, err := j.CancelSettlement(ctx, SettlementChange{MerchantID: "m1", SettlementID: paid.ID, Author: "m1"})
	if err != nil || remaining(t, j, entry.ID) != 45_000 {
		t.Fatalf("annulation du règlement : %v", err)
	}
	active, _ := j.Settlements(ctx, "m1")
	if len(active) != 0 {
		t.Fatalf("règlements en vigueur : %+v", active)
	}
	if _, err := j.Cancel(ctx, Change{MerchantID: "m1", EntryID: entry.ID, Author: "m1"}); err != nil {
		t.Fatalf("le crédit s'annule de nouveau : %v", err)
	}
}

func TestCancelSettlementRefusesUnknownOrOthers(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	paid, _ := j.Settle(ctx, settle(entry.ID, 1_000, "s-1"))
	for _, change := range []SettlementChange{
		{MerchantID: "m1", SettlementID: "inconnu", Author: "m1"},
		{MerchantID: "m2", SettlementID: paid.ID, Author: "m2"},
	} {
		if _, err := j.CancelSettlement(ctx, change); !errors.Is(err, ErrNotActive) {
			t.Errorf("%+v : %v", change, err)
		}
	}
}

// FR-019 : l'effacement emporte aussi les règlements.
func TestEraseAlsoRemovesSettlements(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	entry, _ := j.Record(ctx, credit("c-1"))
	_, _ = j.Settle(ctx, settle(entry.ID, 1_000, "s-1"))
	if err := j.Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}
	if left, _ := j.Settlements(ctx, "m1"); len(left) != 0 {
		t.Fatalf("règlements restants : %+v", left)
	}
}
