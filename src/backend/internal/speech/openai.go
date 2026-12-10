package speech

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
)

const (
	requestTimeout = 25 * time.Second // sous le délai d'écriture du serveur
	maxResponse    = 64 << 10
	language       = "fr" // seule langue du MVP
)

// OpenAICompatible adapte (pattern Adapter) tout serveur exposant
// /audio/transcriptions : whisper.cpp, speaches, OpenAI, Groq…
type OpenAICompatible struct {
	settings Settings
	client   *http.Client
}

// NewOpenAICompatible prépare un client borné en durée, sans redirection pour que
// l'audio et la clé n'aillent que vers l'adresse configurée.
func NewOpenAICompatible(settings Settings) *OpenAICompatible {
	return &OpenAICompatible{settings: settings, client: &http.Client{
		Timeout: requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

// Transcribe implémente Transcriber (FR-002).
func (o *OpenAICompatible) Transcribe(ctx context.Context, audio Audio) (string, error) {
	request, err := o.request(ctx, audio)
	if err != nil {
		return "", err
	}
	response, err := o.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("transcription injoignable : %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("transcription : statut %d", response.StatusCode)
	}
	var answer struct {
		Text string `json:"text"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, maxResponse)).Decode(&answer) != nil {
		return "", errors.New("transcription : réponse hors format")
	}
	return heardOrEmpty(strings.TrimSpace(answer.Text)), nil
}

// heardOrEmpty retourne "" quand le texte n'a ni lettre ni chiffre : sur un silence,
// Whisper rend « ... », qui n'est pas une phrase dite.
func heardOrEmpty(text string) string {
	if strings.IndexFunc(text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) < 0 {
		return ""
	}
	return text
}
