package chat

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var idPattern = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// Service applique les règles de FR-039 au-dessus du dépôt : identifiants et titres valides,
// durée de conservation, titre tiré de la première phrase.
//
// Pattern : Facade.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService crée le service ; now vaut time.Now si nil.
func NewService(repo Repository, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{repo: repo, now: now}
}

// Said enregistre ce que la commerçante vient de dire. Le titre d'une nouvelle conversation est sa première phrase.
func (s *Service) Said(ctx context.Context, merchantID, chatID, text string) error {
	if !idPattern.MatchString(chatID) {
		return ErrInvalidID
	}
	line := Line{Author: AuthorMerch, Text: text, At: s.now()}
	return s.repo.AddUserLine(ctx, merchantID, chatID, truncate(cleaned(text), AutoTitle), line)
}

// Replied enregistre la réponse de l'assistant, seulement si la conversation existe encore.
func (s *Service) Replied(ctx context.Context, merchantID, chatID, text string) error {
	if !idPattern.MatchString(chatID) {
		return ErrInvalidID
	}
	return s.repo.AddReply(ctx, merchantID, chatID, Line{Author: AuthorSystem, Text: text, At: s.now()})
}

// List retourne les conversations conservées : épinglées d'abord, puis les plus récentes. Les expirées sont purgées.
func (s *Service) List(ctx context.Context, merchantID string) ([]Chat, error) {
	cutoff := s.now().Add(-Retention)
	if err := s.repo.Purge(ctx, cutoff); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, merchantID, cutoff)
}

// Open retourne les échanges d'une conversation dans l'ordre.
func (s *Service) Open(ctx context.Context, merchantID, chatID string) ([]Line, error) {
	if !idPattern.MatchString(chatID) {
		return nil, ErrNotFound
	}
	return s.repo.Lines(ctx, merchantID, chatID, s.now().Add(-Retention))
}

// Recent retourne au plus limit derniers échanges, dans l'ordre : c'est le contexte rendu à l'assistant (ADR-008).
func (s *Service) Recent(ctx context.Context, merchantID, chatID string, limit int) ([]Line, error) {
	if !idPattern.MatchString(chatID) {
		return nil, ErrNotFound
	}
	return s.repo.Recent(ctx, merchantID, chatID, s.now().Add(-Retention), limit)
}

// Rename change le titre ; vide ou trop long est refusé.
func (s *Service) Rename(ctx context.Context, merchantID, chatID, title string) error {
	title = cleaned(title)
	if title == "" || utf8.RuneCountInString(title) > MaxTitle {
		return ErrInvalidTitle
	}
	if !idPattern.MatchString(chatID) {
		return ErrNotFound
	}
	return s.repo.Rename(ctx, merchantID, chatID, title)
}

// Pin épingle ou désépingle.
func (s *Service) Pin(ctx context.Context, merchantID, chatID string, pinned bool) error {
	if !idPattern.MatchString(chatID) {
		return ErrNotFound
	}
	return s.repo.Pin(ctx, merchantID, chatID, pinned)
}

// Delete supprime la conversation (jamais une écriture du journal).
func (s *Service) Delete(ctx context.Context, merchantID, chatID string) error {
	if !idPattern.MatchString(chatID) {
		return ErrNotFound
	}
	return s.repo.Delete(ctx, merchantID, chatID)
}

// cleaned retire les caractères de contrôle et les espaces en trop : un titre tient sur une ligne.
func cleaned(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)
	return strings.Join(strings.Fields(text), " ")
}

func truncate(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	return strings.TrimSpace(string([]rune(text)[:limit])) + "…"
}
