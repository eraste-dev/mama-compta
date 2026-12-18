package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"mamancompta/internal/aiconfig"
)

const (
	listTimeout = 15 * time.Second
	listMaxBody = 4 << 20 // OpenRouter annonce plusieurs centaines de modèles
)

// listClient ne suit aucune redirection : la clé n'est envoyée qu'à l'adresse enregistrée.
var listClient = &http.Client{
	Timeout:       listTimeout,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// listModels interroge GET {adresse}/models, le point commun des serveurs compatibles OpenAI (Ollama, OpenRouter,
// OpenAI, Groq, Mistral, Gemini, DeepSeek, NVIDIA…). L'erreur ne contient ni la clé ni la réponse (FR-042).
func listModels(ctx context.Context, p aiconfig.ProviderRef) ([]string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(p.BaseURL, "/")+"/models", nil)
	if err != nil {
		return nil, aiconfig.ErrUnreachable
	}
	if p.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+p.APIKey)
	}
	response, err := listClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w", aiconfig.ErrUnreachable)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w : statut %d", aiconfig.ErrUnreachable, response.StatusCode)
	}
	return namesIn(io.LimitReader(response.Body, listMaxBody))
}

// namesIn lit les identifiants de modèles : {"data":[{"id":"…"}]} (forme OpenAI) ou {"models":[{"name":"…"}]}.
func namesIn(body io.Reader) ([]string, error) {
	var answer struct {
		Data   []struct{ ID string `json:"id"` } `json:"data"`
		Models []struct{ Name string `json:"name"` } `json:"models"`
	}
	if json.NewDecoder(body).Decode(&answer) != nil {
		return nil, aiconfig.ErrUnreachable
	}
	names := make([]string, 0, len(answer.Data)+len(answer.Models))
	for _, d := range answer.Data {
		names = append(names, d.ID)
	}
	for _, m := range answer.Models {
		names = append(names, strings.TrimPrefix(m.Name, "models/")) // Gemini préfixe « models/ »
	}
	return names, nil
}
