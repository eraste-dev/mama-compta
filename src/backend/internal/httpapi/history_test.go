package httpapi

import (
	"context"
	"net/http"
	"testing"

	"mamancompta/internal/chat"
	"mamancompta/internal/chat/chattest"
	"mamancompta/internal/conversation"
)

// recorder garde les messages reçus par le moteur.
type recorder struct {
	Dialogue
	got []conversation.Message
}

func (r *recorder) Handle(ctx context.Context, m conversation.Message) (string, error) {
	r.got = append(r.got, m)
	return "ok", nil
}

// ADR-008 : le moteur reçoit les échanges déjà faits, sans la phrase du moment.
func TestTheEngineReceivesTheEarlierTurnsOfTheChat(t *testing.T) {
	svc := chat.NewService(chattest.NewMemory(), nil)
	_ = svc.Said(context.Background(), "m1", "chat-0001", "bonjour")
	_ = svc.Replied(context.Background(), "m1", "chat-0001", "Bonjour")
	rec := &recorder{Dialogue: newTestConfig().Engine}
	router := NewRouter(Config{Engine: rec, Chats: svc, Now: newTestConfig().Now})
	body := `{"merchantId":"m1","messageId":"a1","text":"et le riz ?","chatId":"chat-0001"}`
	if got := call(router, http.MethodPost, "/api/messages", body); got.Code != 200 {
		t.Fatalf("code %d", got.Code)
	}
	h := rec.got[0].History
	if len(h) != 2 || h[0].Author != "merchant" || h[1].Text != "Bonjour" {
		t.Fatalf("historique : %+v", h)
	}
}

func TestWithoutChatNoHistoryIsSent(t *testing.T) {
	rec := &recorder{Dialogue: newTestConfig().Engine}
	router := NewRouter(Config{Engine: rec, Now: newTestConfig().Now})
	call(router, http.MethodPost, "/api/messages", `{"merchantId":"m1","messageId":"a1","text":"salut"}`)
	if len(rec.got[0].History) != 0 {
		t.Fatalf("historique : %+v", rec.got[0].History)
	}
}
