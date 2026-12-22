package chat_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/chat"
	"mamancompta/internal/chat/chattest"
)

var base = time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)

func newService(now *time.Time) *chat.Service {
	return chat.NewService(chattest.NewMemory(), func() time.Time { return *now })
}

func TestMemoryRespectsTheRepositoryContract(t *testing.T) {
	chattest.RunRepositoryContract(t, func(*testing.T) chat.Repository { return chattest.NewMemory() })
}

func TestTheFirstSentenceBecomesTheTitle(t *testing.T) {
	now := base
	s := newService(&now)
	long := "J'ai vendu du riz pour cinq mille francs à une cliente du marché ce matin"

	_ = s.Said(context.Background(), "m1", "chat-0001", long)

	list, _ := s.List(context.Background(), "m1")
	if len(list) != 1 || !strings.HasSuffix(list[0].Title, "…") || len([]rune(list[0].Title)) > chat.AutoTitle+1 {
		t.Fatalf("liste %+v", list)
	}
}

func TestRenameRefusesEmptyAndTooLongTitles(t *testing.T) {
	now := base
	s := newService(&now)
	_ = s.Said(context.Background(), "m1", "chat-0001", "riz")

	for _, title := range []string{"", "   ", strings.Repeat("a", chat.MaxTitle+1)} {
		if err := s.Rename(context.Background(), "m1", "chat-0001", title); !errors.Is(err, chat.ErrInvalidTitle) {
			t.Fatalf("%q : %v", title, err)
		}
	}
	if err := s.Rename(context.Background(), "m1", "chat-0001", "  Marché\tdu lundi "); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.List(context.Background(), "m1"); list[0].Title != "Marché du lundi" {
		t.Fatalf("liste %+v", list)
	}
}

func TestAMalformedIdentifierIsRefused(t *testing.T) {
	now := base
	s := newService(&now)
	if err := s.Said(context.Background(), "m1", "../x", "riz"); !errors.Is(err, chat.ErrInvalidID) {
		t.Fatalf("err %v", err)
	}
	if _, err := s.Open(context.Background(), "m1", "x"); !errors.Is(err, chat.ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}

// Après 90 jours sans échange, la conversation n'est plus dans la liste ni ouvrable (FR-039).
func TestAConversationExpiresAfterRetention(t *testing.T) {
	now := base
	s := newService(&now)
	_ = s.Said(context.Background(), "m1", "chat-0001", "riz")

	now = base.Add(chat.Retention + time.Hour)

	if list, _ := s.List(context.Background(), "m1"); len(list) != 0 {
		t.Fatalf("liste %+v", list)
	}
	if _, err := s.Open(context.Background(), "m1", "chat-0001"); !errors.Is(err, chat.ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}

// Après un effacement, la réponse ne recrée pas la conversation (FR-019).
func TestAReplyDoesNotRecreateADeletedConversation(t *testing.T) {
	now := base
	s := newService(&now)
	_ = s.Said(context.Background(), "m1", "chat-0001", "effacez mes données")
	_ = s.Delete(context.Background(), "m1", "chat-0001")

	err := s.Replied(context.Background(), "m1", "chat-0001", "C'est fait")

	if !errors.Is(err, chat.ErrNotFound) {
		t.Fatalf("err %v", err)
	}
	if list, _ := s.List(context.Background(), "m1"); len(list) != 0 {
		t.Fatalf("liste %+v", list)
	}
}
