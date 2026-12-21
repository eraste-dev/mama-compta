package assistant

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	requestTimeout = 30 * time.Second
	maxResponse    = 64 << 10
	maxQuestion    = 2_000 // une question de commerçante est courte ; le reste n'a rien à faire au modèle
	maxTurns       = 8     // derniers échanges gardés : assez pour une suite, peu pour rester rapide
	maxAnswer      = 1_200 // lue à voix haute : plus long ne sert à rien
)

//go:embed prompts/chat.v1.txt
var prompt string

// ErrFormat marque une réponse du modèle illisible ; le journal d'activité la distingue d'une panne (FR-044).
var ErrFormat = errors.New("réponse du modèle hors format")

// OpenAICompatible adapte tout serveur exposant /chat/completions (pattern Adapter). Aucune redirection n'est
// suivie : la question et la clé ne vont que vers l'adresse configurée.
type OpenAICompatible struct {
	settings Settings
	client   *http.Client
}

// NewOpenAICompatible prépare un client borné en durée.
func NewOpenAICompatible(settings Settings) *OpenAICompatible {
	return &OpenAICompatible{settings: settings, client: &http.Client{
		Timeout:       requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Reply implémente Assistant.
func (o *OpenAICompatible) Reply(ctx context.Context, in Request) (string, error) {
	request, err := o.request(ctx, in)
	if err != nil {
		return "", err
	}
	response, err := o.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("fournisseur injoignable : %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fournisseur : statut %d", response.StatusCode)
	}
	return decode(io.LimitReader(response.Body, maxResponse))
}

func (o *OpenAICompatible) request(ctx context.Context, in Request) (*http.Request, error) {
	payload := map[string]any{
		"model": o.settings.Model, "temperature": 0.4,
		"messages": messagesOf(in),
	}
	if o.settings.ReasoningEffort != "" {
		payload["reasoning_effort"] = o.settings.ReasoningEffort
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	url := strings.TrimRight(o.settings.BaseURL, "/") + "/chat/completions"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if o.settings.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+o.settings.APIKey)
	}
	return request, nil
}

// messagesOf compose l'échange : consigne, derniers tours (bornés), puis la question.
func messagesOf(in Request) []map[string]string {
	history := in.History
	if len(history) > maxTurns {
		history = history[len(history)-maxTurns:]
	}
	out := []map[string]string{{"role": "system", "content": systemWith(in.Help)}}
	for _, t := range history {
		role := "user"
		if t.Author == "assistant" {
			role = "assistant"
		}
		out = append(out, map[string]string{"role": role, "content": truncate(t.Text, maxAnswer)})
	}
	return append(out, map[string]string{"role": "user", "content": truncate(in.Question, maxQuestion)})
}

// systemWith ajoute à la consigne les textes d'aide retrouvés : ils servent de source, rien de plus.
func systemWith(help []string) string {
	if len(help) == 0 {
		return prompt
	}
	return prompt + "\nTextes d'aide de l'application (sers-toi de eux seulement si la question porte sur l'application) :\n- " + strings.Join(help, "\n- ")
}

func decode(body io.Reader) (string, error) {
	var answer struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.NewDecoder(body).Decode(&answer) != nil || len(answer.Choices) == 0 {
		return "", ErrFormat
	}
	text := strings.TrimSpace(answer.Choices[0].Message.Content)
	if text == "" {
		return "", ErrFormat
	}
	return truncate(text, maxAnswer), nil
}

// truncate coupe sans casser un caractère.
func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}
