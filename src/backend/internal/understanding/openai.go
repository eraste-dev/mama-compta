package understanding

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
	requestTimeout = 20 * time.Second // sous le délai d'écriture du serveur
	maxResponse    = 64 << 10
)

//go:embed prompts/interpret.v1.txt
var prompt string

var errFormat = errors.New("réponse du modèle hors format")

// OpenAICompatible adapte (pattern Adapter) tout serveur exposant
// /chat/completions : Ollama, LM Studio, vLLM, OpenAI, Mistral, Groq…
type OpenAICompatible struct {
	settings Settings
	client   *http.Client
}

// NewOpenAICompatible prépare un client borné en durée, qui ne suit aucune
// redirection pour que la phrase et la clé n'aillent que vers l'adresse configurée.
func NewOpenAICompatible(settings Settings) *OpenAICompatible {
	return &OpenAICompatible{settings: settings, client: &http.Client{
		Timeout: requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

// Interpret implémente Interpreter (FR-003).
func (o *OpenAICompatible) Interpret(ctx context.Context, text string) (Interpretation, error) {
	request, err := o.request(ctx, text)
	if err != nil {
		return Interpretation{}, err
	}
	response, err := o.client.Do(request)
	if err != nil {
		return Interpretation{}, fmt.Errorf("fournisseur injoignable : %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return Interpretation{}, fmt.Errorf("fournisseur : statut %d", response.StatusCode)
	}
	return decode(io.LimitReader(response.Body, maxResponse))
}

func (o *OpenAICompatible) request(ctx context.Context, text string) (*http.Request, error) {
	body, err := json.Marshal(o.payload(text))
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

func decode(body io.Reader) (Interpretation, error) {
	var answer struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	var result Interpretation
	if json.NewDecoder(body).Decode(&answer) != nil || len(answer.Choices) == 0 {
		return result, errFormat
	}
	if json.Unmarshal([]byte(answer.Choices[0].Message.Content), &result) != nil {
		return Interpretation{}, errFormat
	}
	return result, nil
}
