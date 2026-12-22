package httpapi

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/conversation"
	"mamancompta/internal/reporting"
	"mamancompta/internal/review"
)

type fakeReviews struct {
	items []review.Item
	err   error
	calls []string
}

func (f *fakeReviews) Pending() []review.Item { return f.items }
func (f *fakeReviews) Resolve(_ context.Context, id, text, actor string) error {
	f.calls = append(f.calls, "resolve "+id+" "+text+" "+actor)
	return f.err
}
func (f *fakeReviews) Reject(_ context.Context, id, actor string) error {
	f.calls = append(f.calls, "reject "+id+" "+actor)
	return f.err
}

func reviewRouter(f *fakeReviews) http.Handler {
	return NewRouter(Config{Administration: &fakeAdmin{}, Reviews: f})
}

func sampleItems() []review.Item {
	return []review.Item{{ID: "R1", MerchantID: "secret-id", Text: "j'ai vendu du riz pour cinq mil",
		Reason: review.LowConfidence, Status: review.Pending,
		QueuedAt: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)}}
}

// NFR-005 : la file n'est visible et modifiable qu'avec une session.
func TestReviewRoutesRefuseAnonymousCalls(t *testing.T) {
	f := &fakeReviews{items: sampleItems()}
	router := reviewRouter(f)
	for _, r := range []adminRequest{
		{method: http.MethodGet, path: "/api/admin/reviews"},
		{method: http.MethodPost, path: "/api/admin/reviews/R1/resolve", body: `{"text":"x"}`},
		{method: http.MethodPost, path: "/api/admin/reviews/R1/reject", body: `{}`},
	} {
		got := r.send(router)
		if got.Code != http.StatusUnauthorized || strings.Contains(got.Body.String(), "riz") {
			t.Errorf("%s %s : %d %s", r.method, r.path, got.Code, got.Body)
		}
	}
	if len(f.calls) != 0 {
		t.Fatalf("aucune décision sans session : %v", f.calls)
	}
}

// FR-020 : le coach voit le texte, le motif et l'heure ; jamais l'identifiant de la commerçante.
func TestReviewListShowsTextReasonAndTimeOnly(t *testing.T) {
	got := adminRequest{method: http.MethodGet, path: "/api/admin/reviews", cookie: "jeton-valide"}.
		send(reviewRouter(&fakeReviews{items: sampleItems()}))

	want := `[{"id":"R1","text":"j'ai vendu du riz pour cinq mil","reason":"low_confidence","queuedAt":"2026-12-10T09:00:00Z"}]`
	if got.Code != http.StatusOK || got.Body.String() != want {
		t.Fatalf("%d %s", got.Code, got.Body)
	}
	if strings.Contains(got.Body.String(), "secret-id") || got.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("identifiant montré ou réponse mise en cache")
	}
}

func TestReviewListIsAnEmptyArrayWhenNothingWaits(t *testing.T) {
	got := adminRequest{method: http.MethodGet, path: "/api/admin/reviews", cookie: "jeton-valide"}.
		send(reviewRouter(&fakeReviews{}))

	if got.Body.String() != "[]" {
		t.Fatalf("%s", got.Body)
	}
}

// FR-021 : la décision est faite au nom de l'administrateur de la session.
func TestResolveAndRejectCarryTheSessionActor(t *testing.T) {
	f := &fakeReviews{}
	router := reviewRouter(f)

	adminRequest{method: http.MethodPost, path: "/api/admin/reviews/R1/resolve",
		body: `{"text":"j'ai vendu du riz pour 5000 francs"}`, cookie: "jeton-valide"}.send(router)
	adminRequest{method: http.MethodPost, path: "/api/admin/reviews/R2/reject", body: `{}`, cookie: "jeton-valide"}.send(router)

	if len(f.calls) != 2 || f.calls[0] != "resolve R1 j'ai vendu du riz pour 5000 francs admin" ||
		f.calls[1] != "reject R2 admin" {
		t.Fatalf("%v", f.calls)
	}
}

func TestReviewDecisionRefusals(t *testing.T) {
	cases := map[string]struct {
		err    error
		path   string
		body   string
		status int
	}{
		"inconnu":         {review.ErrNotFound, "/api/admin/reviews/R1/resolve", `{"text":"x"}`, http.StatusNotFound},
		"déjà traité":     {review.ErrAlreadyDone, "/api/admin/reviews/R1/reject", `{}`, http.StatusConflict},
		"texte refusé":    {review.ErrInvalidText, "/api/admin/reviews/R1/resolve", `{"text":"x"}`, http.StatusBadRequest},
		"texte absent":    {nil, "/api/admin/reviews/R1/resolve", `{}`, http.StatusBadRequest},
		"identifiant nul": {nil, "/api/admin/reviews/R.1/resolve", `{"text":"x"}`, http.StatusBadRequest},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := adminRequest{method: http.MethodPost, path: c.path, body: c.body, cookie: "jeton-valide"}.
				send(reviewRouter(&fakeReviews{err: c.err}))

			if got.Code != c.status {
				t.Fatalf("%d %s", got.Code, got.Body)
			}
		})
	}
}

func TestReviewDecisionFromAnotherOriginIsRefused(t *testing.T) {
	f := &fakeReviews{}
	got := adminRequest{method: http.MethodPost, path: "/api/admin/reviews/R1/reject", body: `{}`,
		cookie: "jeton-valide", origin: "https://autre.example"}.send(reviewRouter(f))

	if got.Code != http.StatusForbidden || len(f.calls) != 0 {
		t.Fatalf("%d %v", got.Code, f.calls)
	}
}

func TestReviewRoutesAbsentWithoutAQueue(t *testing.T) {
	got := adminRequest{method: http.MethodGet, path: "/api/admin/reviews", cookie: "jeton-valide"}.
		send(adminRouter(&fakeAdmin{}))

	if got.Code != http.StatusNotFound {
		t.Fatalf("%d", got.Code)
	}
}

// fakeDialogue garde le message reçu.
type fakeDialogue struct{ got conversation.Message }

func (f *fakeDialogue) Handle(_ context.Context, msg conversation.Message) (string, error) {
	f.got = msg
	return "ok", nil
}
func (f *fakeDialogue) Expectation(string) conversation.Expectation {
	return conversation.Expectation{}
}
func (f *fakeDialogue) Books(context.Context, string) (reporting.Books, error) {
	return reporting.Books{}, nil
}

// FR-016 : le doute de la transcription arrive jusqu'à la conversation.
func TestMessageCarriesTheTranscriptionDoubt(t *testing.T) {
	dialogue := &fakeDialogue{}
	router := NewRouter(Config{Engine: dialogue})

	got := call(router, http.MethodPost, "/api/messages",
		`{"merchantId":"m1","messageId":"a","text":"oui","doubtful":true}`)

	if got.Code != http.StatusOK || !dialogue.got.Doubtful {
		t.Fatalf("%d %+v", got.Code, dialogue.got)
	}
}

// Bout en bout, avec la vraie file : un vocal en attente est corrigé par le coach connecté,
// la décision est tracée sur disque avec son nom, et la liste se vide (FR-016, FR-021).
func TestReviewFlowWithTheRealQueue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reviews.jsonl")
	queue, err := review.Open(path, review.Sources{Now: time.Now, NewID: func() string { return "R1" }})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = queue.Submit(context.Background(),
		review.Submission{MerchantID: "m1", Text: "cinq mil de riz", Reason: review.UnclearTwice})
	router := NewRouter(Config{Administration: &fakeAdmin{}, Reviews: queue})

	got := adminRequest{method: http.MethodPost, path: "/api/admin/reviews/R1/resolve",
		body: `{"text":"j'ai vendu du riz pour 5000 francs"}`, cookie: "jeton-valide"}.send(router)

	if got.Code != http.StatusOK || got.Body.String() != "[]" {
		t.Fatalf("%d %s", got.Code, got.Body)
	}
	raw, _ := os.ReadFile(path) //nolint:gosec // fichier de test
	for _, want := range []string{`"by":"admin"`, `"before":"cinq mil de riz"`, `"after":"j'ai vendu du riz pour 5000 francs"`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("trace absente (%s) : %s", want, raw)
		}
	}
	again := adminRequest{method: http.MethodPost, path: "/api/admin/reviews/R1/reject", body: `{}`, cookie: "jeton-valide"}.send(router)
	if again.Code != http.StatusConflict {
		t.Fatalf("déjà traité : %d", again.Code)
	}
}
