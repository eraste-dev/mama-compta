package entries

import (
	"context"
	"errors"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

// FR-033, D2 : sans date dite, l'opération est celle du jour, pas l'heure d'envoi.
func TestRecordDefaultsOccurredOnToToday(t *testing.T) {
	entry, err := newTestJournal().Record(context.Background(), sale("m-1"))
	if err != nil || !entry.OccurredOn.Equal(today) {
		t.Fatalf("date par défaut : %v %v", entry.OccurredOn, err)
	}
}

// FR-033, D2 : aucune limite dans le passé ; seule l'heure est écartée.
func TestRecordKeepsAPastDayWithoutTimeOfDay(t *testing.T) {
	draft := sale("m-1")
	draft.OccurredOn = time.Date(2026, 11, 19, 15, 42, 0, 0, time.UTC)
	entry, err := newTestJournal().Record(context.Background(), draft)
	want := time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC)
	if err != nil || !entry.OccurredOn.Equal(want) {
		t.Fatalf("jour passé : %v %v", entry.OccurredOn, err)
	}
	if !entry.RecordedAt.Equal(time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("la date d'enregistrement doit rester celle du jour : %v", entry.RecordedAt)
	}
}

// FR-033, D2 : on ne note que ce qui est déjà passé.
func TestRecordRefusesAFutureDay(t *testing.T) {
	draft := sale("m-1")
	draft.OccurredOn = today.AddDate(0, 0, 1)
	if _, err := newTestJournal().Record(context.Background(), draft); !errors.Is(err, ErrFutureDate) {
		t.Fatalf("jour futur : %v", err)
	}
}

// FR-034, D1 : seuls une vente et un achat se règlent plus tard.
func TestRecordAcceptsPendingOnlyForSaleAndPurchase(t *testing.T) {
	for kind, ok := range map[Kind]bool{Sale: true, Purchase: true, BusinessExpense: false, PersonalExpense: false, Savings: false} {
		draft := sale("m-1")
		draft.Kind, draft.Payment = kind, Pending
		_, err := newTestJournal().Record(context.Background(), draft)
		if ok != (err == nil) {
			t.Errorf("nature %d à crédit : erreur %v", kind, err)
		}
	}
}

func TestRecordRefusesAnUnknownPayment(t *testing.T) {
	draft := sale("m-1")
	draft.Payment = Payment(9)
	if _, err := newTestJournal().Record(context.Background(), draft); !errors.Is(err, ErrInvalidDraft) {
		t.Fatalf("état inconnu : %v", err)
	}
}

// FR-033, D3 : l'estimation et le tiers sont gardés tels quels.
func TestRecordKeepsEstimateAndCounterparty(t *testing.T) {
	draft := sale("m-1")
	draft.Estimated, draft.Counterparty = true, "client A"
	entry, err := newTestJournal().Record(context.Background(), draft)
	if err != nil || !entry.Estimated || entry.Counterparty != "client A" {
		t.Fatalf("estimation : %+v %v", entry, err)
	}
}

// Les anciennes lignes n'ont pas de date d'opération : leur jour d'enregistrement en tient lieu.
func TestDayFallsBackToRecordingDay(t *testing.T) {
	old := Entry{RecordedAt: time.Date(2026, 12, 3, 17, 30, 0, 0, time.UTC)}
	if got := old.Day(); !got.Equal(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("jour de repli : %v", got)
	}
}

// Une correction garde la date de l'opération d'origine (le résultat du jour reste juste).
func TestCorrectKeepsOccurredOn(t *testing.T) {
	j, ctx := newTestJournal(), context.Background()
	draft := sale("m-1")
	draft.OccurredOn = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	old, _ := j.Record(ctx, draft)
	fixed, err := j.Correct(ctx, Change{MerchantID: "m1", EntryID: old.ID, Author: "m1"}, 60_000)
	if err != nil || !fixed.OccurredOn.Equal(draft.OccurredOn) {
		t.Fatalf("correction : %+v %v", fixed, err)
	}
}
