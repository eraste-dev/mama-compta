// Package entriestest fournit les tests de contrat du port entries.Repository (ADR-006) :
// écrits une fois, ils passent sur chaque adaptateur (mémoire, fichier, SQLite, plus tard
// PostgreSQL). Un écart de comportement entre deux bases apparaît alors tout de suite.
package entriestest

import (
	"context"
	"testing"
	"time"

	"mamancompta/internal/entries"
)

var morning = time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)

func entry(id, merchant string) entries.Entry {
	return entries.Entry{
		Draft: entries.Draft{
			MerchantID: merchant, Kind: entries.Sale, Amount: 5000, Label: "riz", Author: merchant,
			SourceID: "msg-" + id, OccurredOn: morning.Add(-24 * time.Hour), Estimated: true,
			Payment: entries.Pending, Counterparty: "Mariam",
		},
		ID: id, RecordedAt: morning, Replaces: "avant", Cancelled: true,
	}
}

func settlement(id, merchant, entryID string) entries.Settlement {
	return entries.Settlement{
		ID: id, MerchantID: merchant, EntryID: entryID, Amount: 2000, OccurredOn: morning,
		RecordedAt: morning, Author: merchant, SourceID: "reg-" + id, Replaces: "avant", Cancelled: true,
	}
}

func sameEntry(a, b entries.Entry) bool {
	return a.ID == b.ID && a.MerchantID == b.MerchantID && a.Kind == b.Kind && a.Amount == b.Amount &&
		a.Label == b.Label && a.SourceID == b.SourceID && a.Author == b.Author &&
		a.OccurredOn.Equal(b.OccurredOn) && a.RecordedAt.Equal(b.RecordedAt) &&
		a.Estimated == b.Estimated && a.Payment == b.Payment && a.Counterparty == b.Counterparty &&
		a.Replaces == b.Replaces && a.Cancelled == b.Cancelled
}

func sameSettlement(a, b entries.Settlement) bool {
	return a.ID == b.ID && a.MerchantID == b.MerchantID && a.EntryID == b.EntryID &&
		a.Amount == b.Amount && a.OccurredOn.Equal(b.OccurredOn) && a.RecordedAt.Equal(b.RecordedAt) &&
		a.Author == b.Author && a.SourceID == b.SourceID && a.Replaces == b.Replaces &&
		a.Cancelled == b.Cancelled
}

// RunRepositoryContract exécute le contrat sur le stockage que `open` retourne, vide à chaque appel.
func RunRepositoryContract(t *testing.T, open func(t *testing.T) entries.Repository) {
	t.Helper()
	t.Run("rend chaque champ tel qu'il a été écrit", func(t *testing.T) { roundTrip(t, open(t)) })
	t.Run("garde l'ordre d'ajout et sépare les commerçantes", func(t *testing.T) { ordering(t, open(t)) })
	t.Run("efface une seule commerçante, règlements compris", func(t *testing.T) { erasure(t, open(t)) })
	t.Run("ne rend rien pour une commerçante inconnue", func(t *testing.T) { unknown(t, open(t)) })
}

func roundTrip(t *testing.T, repo entries.Repository) {
	ctx := context.Background()
	if err := repo.Append(ctx, entry("e1", "m1")); err != nil {
		t.Fatal(err)
	}
	if err := repo.AppendSettlement(ctx, settlement("s1", "m1", "e1")); err != nil {
		t.Fatal(err)
	}
	gotEntries, err := repo.List(ctx, "m1")
	if err != nil || len(gotEntries) != 1 || !sameEntry(gotEntries[0], entry("e1", "m1")) {
		t.Fatalf("écriture : %+v, %v", gotEntries, err)
	}
	gotSettlements, err := repo.ListSettlements(ctx, "m1")
	if err != nil || len(gotSettlements) != 1 || !sameSettlement(gotSettlements[0], settlement("s1", "m1", "e1")) {
		t.Fatalf("règlement : %+v, %v", gotSettlements, err)
	}
}

func ordering(t *testing.T, repo entries.Repository) {
	ctx := context.Background()
	for _, e := range []entries.Entry{entry("e1", "m1"), entry("e2", "m2"), entry("e3", "m1")} {
		if err := repo.Append(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.List(ctx, "m1")
	if err != nil || len(got) != 2 || got[0].ID != "e1" || got[1].ID != "e3" {
		t.Fatalf("m1 : %+v, %v", got, err)
	}
}

func erasure(t *testing.T, repo entries.Repository) {
	ctx := context.Background()
	for _, e := range []entries.Entry{entry("e1", "m1"), entry("e2", "m2")} {
		if err := repo.Append(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []entries.Settlement{settlement("s1", "m1", "e1"), settlement("s2", "m2", "e2")} {
		if err := repo.AppendSettlement(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}
	gone, _ := repo.List(ctx, "m1")
	goneSettlements, _ := repo.ListSettlements(ctx, "m1")
	kept, _ := repo.List(ctx, "m2")
	keptSettlements, _ := repo.ListSettlements(ctx, "m2")
	if len(gone) != 0 || len(goneSettlements) != 0 || len(kept) != 1 || len(keptSettlements) != 1 {
		t.Fatalf("effacés %d/%d, gardés %d/%d", len(gone), len(goneSettlements), len(kept), len(keptSettlements))
	}
}

func unknown(t *testing.T, repo entries.Repository) {
	ctx := context.Background()
	got, err := repo.List(ctx, "personne")
	settled, errSettled := repo.ListSettlements(ctx, "personne")
	if err != nil || errSettled != nil || len(got) != 0 || len(settled) != 0 {
		t.Fatalf("inconnue : %+v %+v, %v %v", got, settled, err, errSettled)
	}
}
