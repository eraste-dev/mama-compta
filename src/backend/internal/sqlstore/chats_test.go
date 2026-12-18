package sqlstore

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"mamancompta/internal/aiconfig"
	"mamancompta/internal/aiconfig/aitest"
	"mamancompta/internal/chat"
	"mamancompta/internal/chat/chattest"
)

func TestChatsRespectTheRepositoryContract(t *testing.T) {
	chattest.RunRepositoryContract(t, func(t *testing.T) chat.Repository {
		store, err := Open(filepath.Join(t.TempDir(), "test.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store.Chats()
	})
}

// « Effacez mes données » supprime aussi les conversations et leurs échanges (FR-019).
func TestEraseAlsoDeletesTheChats(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx, at := context.Background(), time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	_ = store.Chats().AddUserLine(ctx, "m1", "chat-0001", "riz", chat.Line{Author: chat.AuthorMerch, Text: "riz", At: at})

	if err := store.Entries().Erase(ctx, "m1"); err != nil {
		t.Fatal(err)
	}

	if list, _ := store.Chats().List(ctx, "m1", at.Add(-time.Hour)); len(list) != 0 {
		t.Fatalf("conversations restantes : %+v", list)
	}
	var lines int64
	store.db.Model(&chatLineRow{}).Count(&lines)
	if lines != 0 {
		t.Fatalf("échanges restants : %d", lines)
	}
}

func TestAIConfigRespectsTheRepositoryContract(t *testing.T) {
	aitest.RunRepositoryContract(t, func(t *testing.T) aiconfig.Repository {
		store, err := Open(filepath.Join(t.TempDir(), "test.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store.AIConfig()
	})
}
