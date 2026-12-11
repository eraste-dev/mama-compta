package review

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

// open prépare une file dont l'horloge avance d'une minute à chaque appel.
func open(t *testing.T, path string) *Queue {
	t.Helper()
	tick, id := start, 0
	queue, err := Open(path, Sources{
		Now:   func() time.Time { tick = tick.Add(time.Minute); return tick },
		NewID: func() string { id++; return fmt.Sprintf("r%d", id) },
	})
	if err != nil {
		t.Fatal(err)
	}
	return queue
}

func submit(t *testing.T, q *Queue, text string) Item {
	t.Helper()
	item, err := q.Submit(context.Background(), Submission{MerchantID: "m1", Text: text, Reason: LowConfidence})
	if err != nil {
		t.Fatal(err)
	}
	return item
}

// FR-016 : le vocal mis en revue apparaît, du plus ancien au plus récent.
func TestPendingListsOldestFirst(t *testing.T) {
	q := open(t, "")
	submit(t, q, "premier")
	submit(t, q, "second")
	got := q.Pending()
	if len(got) != 2 || got[0].Text != "premier" || got[1].Text != "second" {
		t.Fatalf("ordre inattendu : %+v", got)
	}
	if got[0].Reason != LowConfidence || got[0].Status != Pending {
		t.Fatalf("motif ou statut : %+v", got[0])
	}
}

func TestSubmitRefusesEmptyOrTooLongText(t *testing.T) {
	q := open(t, "")
	for _, text := range []string{"", "   ", strings.Repeat("a", maxText+1)} {
		_, err := q.Submit(context.Background(), Submission{MerchantID: "m1", Text: text, Reason: LowConfidence})
		if !errors.Is(err, ErrInvalidText) {
			t.Fatalf("%q : %v", text, err)
		}
	}
	if len(q.Pending()) != 0 {
		t.Fatal("rien ne devait entrer dans la file")
	}
}

// FR-021 : la correction est tracée (qui, quand, avant, après) et sort de la file.
func TestResolveTracesWhoWhenBeforeAfter(t *testing.T) {
	q := open(t, "")
	item := submit(t, q, "j'ai vendu du riz pour cinq mil")
	if err := q.Resolve(context.Background(), item.ID, "j'ai vendu du riz pour 5000 francs", "coach1"); err != nil {
		t.Fatal(err)
	}
	if len(q.Pending()) != 0 {
		t.Fatal("un vocal traité ne reste pas en attente")
	}
	done, _ := q.Find(item.ID)
	if done.Status != Done || done.ReviewedBy != "coach1" || done.Before != item.Text ||
		done.After != "j'ai vendu du riz pour 5000 francs" || done.ReviewedAt.IsZero() {
		t.Fatalf("trace incomplète : %+v", done)
	}
}

func TestRejectTracesWhoAndWhen(t *testing.T) {
	q := open(t, "")
	item := submit(t, q, "inaudible")
	if err := q.Reject(context.Background(), item.ID, "coach1"); err != nil {
		t.Fatal(err)
	}
	done, _ := q.Find(item.ID)
	if done.Status != Rejected || done.ReviewedBy != "coach1" || len(q.Pending()) != 0 {
		t.Fatalf("rejet : %+v", done)
	}
}

func TestReviewRefusals(t *testing.T) {
	q := open(t, "")
	item := submit(t, q, "texte")
	ctx := context.Background()
	if err := q.Resolve(ctx, "inconnu", "x", "c"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("inconnu : %v", err)
	}
	if err := q.Resolve(ctx, item.ID, "  ", "c"); !errors.Is(err, ErrInvalidText) {
		t.Fatalf("texte vide : %v", err)
	}
	_ = q.Reject(ctx, item.ID, "c")
	if err := q.Resolve(ctx, item.ID, "x", "c"); !errors.Is(err, ErrAlreadyDone) {
		t.Fatalf("déjà traité : %v", err)
	}
	if err := q.Reject(ctx, item.ID, "c"); !errors.Is(err, ErrAlreadyDone) {
		t.Fatalf("déjà traité : %v", err)
	}
}

// NFR-002 : un redémarrage ne perd ni les vocaux en attente ni les décisions.
func TestStateSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reviews.jsonl")
	first := open(t, path)
	kept := submit(t, first, "reste en attente")
	treated := submit(t, first, "à traiter")
	if err := first.Resolve(context.Background(), treated.ID, "corrigé", "coach1"); err != nil {
		t.Fatal(err)
	}
	again := open(t, path)
	pending := again.Pending()
	if len(pending) != 1 || pending[0].ID != kept.ID {
		t.Fatalf("en attente : %+v", pending)
	}
	if got, _ := again.Find(treated.ID); got.Status != Done || got.After != "corrigé" {
		t.Fatalf("décision perdue : %+v", got)
	}
}

func TestOpenRefusesCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reviews.jsonl")
	if err := os.WriteFile(path, []byte("{pas du json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path, Sources{Now: time.Now, NewID: func() string { return "x" }}); err == nil {
		t.Fatal("un fichier corrompu doit arrêter le démarrage")
	}
}

// Une écriture impossible n'est jamais avalée : rien n'entre en mémoire non plus.
func TestSubmitFailsWhenFileIsNotWritable(t *testing.T) {
	q := open(t, filepath.Join(t.TempDir(), "absent", "reviews.jsonl"))
	_, err := q.Submit(context.Background(), Submission{MerchantID: "m1", Text: "texte", Reason: LowConfidence})
	if err == nil || len(q.Pending()) != 0 {
		t.Fatalf("err=%v en attente=%d", err, len(q.Pending()))
	}
}

func TestQueueIsBounded(t *testing.T) {
	q := open(t, "")
	for i := 0; i < maxPending; i++ {
		submit(t, q, fmt.Sprintf("vocal %d", i))
	}
	_, err := q.Submit(context.Background(), Submission{MerchantID: "m1", Text: "trop", Reason: LowConfidence})
	if !errors.Is(err, ErrQueueFull) {
		t.Fatalf("file pleine : %v", err)
	}
}

// NFR-006 : le fichier ne garde que le texte, l'heure et le motif.
func TestFileHoldsNoAudioField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reviews.jsonl")
	submit(t, open(t, path), "bonjour")
	raw, err := os.ReadFile(path) //nolint:gosec // fichier de test
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "audio") {
		t.Fatalf("aucune trace d'audio attendue : %s", raw)
	}
}
