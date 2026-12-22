package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/conversation"
	"mamancompta/internal/entries"
)

func newTestRouter() http.Handler { return NewRouter(newTestConfig()) }

func newTestConfig() Config {
	next := 0
	now := func() time.Time { return time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC) }
	sources := entries.Sources{Now: now, NewID: func() string { next++; return strconv.Itoa(next) }}
	journal := entries.NewJournal(entries.NewMemoryRepository(), sources)
	return Config{Engine: conversation.NewEngine(journal, now), Now: now}
}

func call(router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "http://127.0.0.1:8080"+path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestHealth(t *testing.T) {
	response := call(newTestRouter(), http.MethodGet, "/health", "")
	if response.Code != http.StatusOK || response.Body.String() != `{"status":"ok"}` {
		t.Fatalf("réponse : %d %s", response.Code, response.Body)
	}
}

func TestSaleThroughTheAPI(t *testing.T) {
	router := newTestRouter()
	for i, text := range []string{"bonjour", "oui", "j'ai vendu pour 65 000 de riz", "oui"} {
		body := `{"merchantId":"demo-1","messageId":"m` + strconv.Itoa(i) + `","text":"` + text + `"}`
		if response := call(router, http.MethodPost, "/api/messages", body); response.Code != http.StatusOK {
			t.Fatalf("%q : %d %s", text, response.Code, response.Body)
		}
	}
	body := call(router, http.MethodGet, "/api/merchants/demo-1/journal", "").Body.String()
	for _, want := range []string{`"amount":65000`, `"kind":"sale"`, `"day":{"net":65000,"hasData":true}`} {
		if !strings.Contains(body, want) {
			t.Fatalf("journal : %s ; attendu %s", body, want)
		}
	}
}

func TestInvalidRequestsAreRefused(t *testing.T) {
	router := newTestRouter()
	long := strings.Repeat("a", 501)
	for _, body := range []string{
		`{`, `{}`, `{"merchantId":"../x","messageId":"m","text":"a"}`,
		`{"merchantId":"demo-1","messageId":"m","text":"` + long + `"}`,
	} {
		if got := call(router, http.MethodPost, "/api/messages", body).Code; got != http.StatusBadRequest {
			t.Errorf("%.40s : %d", body, got)
		}
	}
}

// Un site tiers ouvert dans le navigateur ne doit pas pouvoir piloter l'API locale.
func TestForeignHostAndFormPostsAreRefused(t *testing.T) {
	router := newTestRouter()
	rebinding := httptest.NewRequest(http.MethodGet, "http://attacker.example/health", nil)
	form := httptest.NewRequest(http.MethodPost, "http://localhost/api/messages", strings.NewReader("{}"))
	form.Header.Set("Content-Type", "text/plain")
	for request, want := range map[*http.Request]int{rebinding: 403, form: 415} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != want {
			t.Errorf("%s : %d ; attendu %d", request.URL, response.Code, want)
		}
	}
}

func TestReplyTellsWhatIsExpected(t *testing.T) {
	router := newTestRouter()
	var body string
	for i, text := range []string{"bonjour", "oui", "j'ai vendu pour 65 000 de riz"} {
		request := `{"merchantId":"demo-1","messageId":"e` + strconv.Itoa(i) + `","text":"` + text + `"}`
		body = call(router, http.MethodPost, "/api/messages", request).Body.String()
	}
	want := `"expects":"yes_no","proposal":{"kind":"sale","amount":65000}`
	if !strings.Contains(body, want) {
		t.Fatalf("réponse : %s", body)
	}
}

// FR-033, FR-034 : le suivi dit le crédit, le reste dû, l'estimation et le jour de l'opération.
func TestJournalShowsCreditEstimateAndDay(t *testing.T) {
	router := newTestRouter()
	texts := []string{
		"bonjour", "oui", "hier j'ai vendu 45 000 à crédit à Awa", "oui",
		"aujourd'hui j'ai vendu environ 10 000 en tout", "oui",
	}
	for i, text := range texts {
		body := `{"merchantId":"demo-1","messageId":"c` + strconv.Itoa(i) + `","text":"` + text + `"}`
		if response := call(router, http.MethodPost, "/api/messages", body); response.Code != http.StatusOK {
			t.Fatalf("%q : %d %s", text, response.Code, response.Body)
		}
	}
	body := call(router, http.MethodGet, "/api/merchants/demo-1/journal", "").Body.String()
	for _, want := range []string{
		`"pending":true`, `"left":45000`, `"counterparty":"Awa"`, `"estimated":true`,
		`"occurredOn":"2026-`, `"toCollect":45000`, `"toPay":0`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("journal : %s ; attendu %s", body, want)
		}
	}
}
