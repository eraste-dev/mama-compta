// Package knowledge est la base d'aide locale : de courts textes sur l'application, retrouvés par le sens
// de la question (vecteurs). Elle ne contient aucune donnée de commerçante (ADR-008, FR-043).
package knowledge

import "context"

// Embedder transforme des textes en vecteurs. Pattern : Strategy (le modèle se change depuis le back-office).
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

// Article est un texte d'aide : un titre court et quelques phrases simples.
type Article struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Settings sont les réglages d'un fournisseur compatible OpenAI.
type Settings struct {
	BaseURL string
	Model   string
	APIKey  string // vide pour un serveur local
}
