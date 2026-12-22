package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/digest"
)

func TestOutboxListsSystemMessages(t *testing.T) {
	box := digest.NewMailbox(func() time.Time { return time.Date(2026, 12, 10, 19, 0, 0, 0, time.UTC) })
	_ = box.Send(context.Background(), "demo-1", "Bonsoir.")
	config := newTestConfig()
	config.Outbox = box
	router := NewRouter(config)
	body := call(router, http.MethodGet, "/api/merchants/demo-1/outbox", "").Body.String()
	if !strings.Contains(body, `"text":"Bonsoir."`) {
		t.Fatalf("boîte : %s", body)
	}
	if got := call(router, http.MethodGet, "/api/merchants/demo-2/outbox", "").Body.String(); got != `{"messages":[]}` {
		t.Fatalf("boîte vide : %s", got)
	}
}

func TestOutboxIsAbsentWithoutAMailbox(t *testing.T) {
	if code := call(newTestRouter(), http.MethodGet, "/api/merchants/demo-1/outbox", "").Code; code != http.StatusNotFound {
		t.Fatalf("code : %d", code)
	}
}

func TestOutboxRefusesABadMerchantID(t *testing.T) {
	config := newTestConfig()
	config.Outbox = digest.NewMailbox(time.Now)
	if code := call(NewRouter(config), http.MethodGet, "/api/merchants/a%20b/outbox", "").Code; code == http.StatusOK {
		t.Fatalf("code : %d", code)
	}
}
