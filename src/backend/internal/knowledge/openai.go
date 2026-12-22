package knowledge

import (
	"bytes"
	"context"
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
	maxResponse    = 4 << 20 // quelques dizaines de vecteurs de ~1000 nombres
	maxTexts       = 64
)

// ErrFormat marque une réponse du modèle illisible ; le journal d'activité la distingue d'une panne (FR-044).
var ErrFormat = errors.New("réponse du modèle de vecteurs hors format")

// OpenAICompatible adapte tout serveur exposant /embeddings (Ollama, vLLM, OpenAI…). Pattern : Adapter.
// Aucune redirection n'est suivie : les textes et la clé ne vont que vers l'adresse configurée.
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

// Embed implémente Embedder : un vecteur par texte, dans l'ordre.
func (o *OpenAICompatible) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 || len(texts) > maxTexts {
		return nil, fmt.Errorf("%w : %d textes", ErrFormat, len(texts))
	}
	body, err := json.Marshal(map[string]any{"model": o.settings.Model, "input": texts})
	if err != nil {
		return nil, err
	}
	url := strings.TrimRight(o.settings.BaseURL, "/") + "/embeddings"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if o.settings.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+o.settings.APIKey)
	}
	response, err := o.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fournisseur injoignable : %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fournisseur : statut %d", response.StatusCode)
	}
	return decode(io.LimitReader(response.Body, maxResponse), len(texts))
}

func decode(body io.Reader, want int) ([][]float32, error) {
	var answer struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if json.NewDecoder(body).Decode(&answer) != nil || len(answer.Data) != want {
		return nil, ErrFormat
	}
	vectors := make([][]float32, want)
	for _, d := range answer.Data {
		if d.Index < 0 || d.Index >= want || len(d.Embedding) == 0 || vectors[d.Index] != nil {
			return nil, ErrFormat
		}
		vectors[d.Index] = d.Embedding
	}
	return vectors, nil
}
