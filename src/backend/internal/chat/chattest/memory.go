// Package chattest fournit un dépôt de conversations en mémoire et le contrat que tout dépôt doit respecter.
package chattest

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"mamancompta/internal/chat"
)

type stored struct {
	chat  chat.Chat
	lines []chat.Line
}

// Memory est un dépôt en mémoire, pour les tests.
//
// Pattern : Repository (adaptateur de test).
type Memory struct {
	mu    sync.Mutex
	chats map[string]*stored // clé : commerçante + « / » + conversation
}

var _ chat.Repository = (*Memory)(nil)

// NewMemory crée un dépôt vide.
func NewMemory() *Memory { return &Memory{chats: map[string]*stored{}} }

func key(merchantID, chatID string) string { return merchantID + "/" + chatID }

// AddUserLine voir chat.Repository.
func (m *Memory) AddUserLine(_ context.Context, merchantID, chatID, title string, line chat.Line) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.chats[key(merchantID, chatID)]
	if !ok {
		m.prune(merchantID)
		item = &stored{chat: chat.Chat{ID: chatID, Title: title}}
		m.chats[key(merchantID, chatID)] = item
	}
	return m.add(item, line)
}

// prune garde la place d'une nouvelle conversation : la plus ancienne non épinglée part.
func (m *Memory) prune(merchantID string) {
	var oldest string
	count := 0
	for k, item := range m.chats {
		if !strings.HasPrefix(k, merchantID+"/") {
			continue
		}
		count++
		if !item.chat.Pinned && (oldest == "" || item.chat.UpdatedAt.Before(m.chats[oldest].chat.UpdatedAt)) {
			oldest = k
		}
	}
	if count >= chat.MaxPerMerch && oldest != "" {
		delete(m.chats, oldest)
	}
}

func (m *Memory) add(item *stored, line chat.Line) error {
	if len(item.lines) >= chat.MaxLines {
		return chat.ErrFull
	}
	item.lines = append(item.lines, line)
	item.chat.UpdatedAt = line.At
	return nil
}

// AddReply voir chat.Repository.
func (m *Memory) AddReply(_ context.Context, merchantID, chatID string, line chat.Line) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.chats[key(merchantID, chatID)]
	if !ok {
		return chat.ErrNotFound
	}
	return m.add(item, line)
}

// List voir chat.Repository.
func (m *Memory) List(_ context.Context, merchantID string, since time.Time) ([]chat.Chat, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []chat.Chat
	for k, item := range m.chats {
		if strings.HasPrefix(k, merchantID+"/") && !item.chat.UpdatedAt.Before(since) {
			out = append(out, item.chat)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Pinned != out[j].Pinned {
			return out[i].Pinned
		}
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out, nil
}

// Lines voir chat.Repository.
func (m *Memory) Lines(_ context.Context, merchantID, chatID string, since time.Time) ([]chat.Line, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.chats[key(merchantID, chatID)]
	if !ok || item.chat.UpdatedAt.Before(since) {
		return nil, chat.ErrNotFound
	}
	return append([]chat.Line(nil), item.lines...), nil
}

// Recent voir chat.Repository.
func (m *Memory) Recent(_ context.Context, merchantID, chatID string, since time.Time, limit int) ([]chat.Line, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.chats[key(merchantID, chatID)]
	if !ok || item.chat.UpdatedAt.Before(since) {
		return nil, chat.ErrNotFound
	}
	lines := item.lines
	if limit >= 0 && len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	return append([]chat.Line(nil), lines...), nil
}

func (m *Memory) change(merchantID, chatID string, apply func(*chat.Chat)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.chats[key(merchantID, chatID)]
	if !ok {
		return chat.ErrNotFound
	}
	apply(&item.chat)
	return nil
}

// Rename voir chat.Repository.
func (m *Memory) Rename(_ context.Context, merchantID, chatID, title string) error {
	return m.change(merchantID, chatID, func(c *chat.Chat) { c.Title = title })
}

// Pin voir chat.Repository.
func (m *Memory) Pin(_ context.Context, merchantID, chatID string, pinned bool) error {
	return m.change(merchantID, chatID, func(c *chat.Chat) { c.Pinned = pinned })
}

// Delete voir chat.Repository.
func (m *Memory) Delete(_ context.Context, merchantID, chatID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.chats[key(merchantID, chatID)]; !ok {
		return chat.ErrNotFound
	}
	delete(m.chats, key(merchantID, chatID))
	return nil
}

// Purge voir chat.Repository.
func (m *Memory) Purge(_ context.Context, before time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, item := range m.chats {
		if item.chat.UpdatedAt.Before(before) {
			delete(m.chats, k)
		}
	}
	return nil
}
