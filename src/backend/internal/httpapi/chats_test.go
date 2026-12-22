package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"mamancompta/internal/chat"
	"mamancompta/internal/chat/chattest"
)

const chatsPath = "/api/merchants/m1/chats"

// FR-039 : sans service, les adresses n'existent pas.
func TestChatRoutesAreAbsentWithoutService(t *testing.T) {
	if got := call(newTestRouter(), http.MethodGet, chatsPath, "").Code; got != http.StatusNotFound {
		t.Fatalf("code %d", got)
	}
}

func TestAChatCanBeListedOpenedRenamedPinnedAndDeleted(t *testing.T) {
	svc := chat.NewService(chattest.NewMemory(), nil)
	router := NewRouter(Config{Chats: svc, Registry: &fakeRegistry{issued: map[string]bool{"m1": true}}})
	_ = svc.Said(context.Background(), "m1", "chat-0001", "riz")

	if list := call(router, http.MethodGet, chatsPath, ""); list.Code != 200 || !strings.Contains(list.Body.String(), "chat-0001") {
		t.Fatalf("liste %d %s", list.Code, list.Body.String())
	}
	if got := call(router, http.MethodGet, chatsPath+"/chat-0001", ""); got.Code != 200 || !strings.Contains(got.Body.String(), "riz") {
		t.Fatalf("ouverture %d %s", got.Code, got.Body.String())
	}
	if got := call(router, http.MethodPatch, chatsPath+"/chat-0001", `{"title":"Marché","pinned":true}`); got.Code != http.StatusNoContent {
		t.Fatalf("modification %d", got.Code)
	}
	if got := call(router, http.MethodDelete, chatsPath+"/chat-0001", ""); got.Code != http.StatusNoContent {
		t.Fatalf("suppression %d", got.Code)
	}
	if got := call(router, http.MethodGet, chatsPath+"/chat-0001", ""); got.Code != http.StatusNotFound {
		t.Fatalf("après suppression %d", got.Code)
	}
}

// NFR-005 : la conversation d'une autre commerçante répond comme une conversation inexistante.
func TestAnotherMerchantsChatLooksNonexistent(t *testing.T) {
	svc := chat.NewService(chattest.NewMemory(), nil)
	router := NewRouter(Config{Chats: svc, Registry: &fakeRegistry{issued: map[string]bool{"m1": true, "m2": true}}})
	_ = svc.Said(context.Background(), "m1", "chat-0001", "riz")

	other := call(router, http.MethodGet, "/api/merchants/m2/chats/chat-0001", "")
	missing := call(router, http.MethodGet, "/api/merchants/m2/chats/chat-9999", "")

	if other.Code != http.StatusNotFound || other.Body.String() != missing.Body.String() {
		t.Fatalf("%d %q / %d %q", other.Code, other.Body.String(), missing.Code, missing.Body.String())
	}
}

func TestAnInvalidTitleIsRefused(t *testing.T) {
	svc := chat.NewService(chattest.NewMemory(), nil)
	router := NewRouter(Config{Chats: svc, Registry: &fakeRegistry{issued: map[string]bool{"m1": true}}})
	_ = svc.Said(context.Background(), "m1", "chat-0001", "riz")

	if got := call(router, http.MethodPatch, chatsPath+"/chat-0001", `{"title":"  "}`); got.Code != http.StatusBadRequest {
		t.Fatalf("code %d", got.Code)
	}
}
