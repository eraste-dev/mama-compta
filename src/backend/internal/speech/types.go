// Package speech transcrit un vocal en texte (FR-002). L'audio n'est ni conservé ni
// journalisé.
package speech

import "context"

// Audio est un vocal tel que reçu.
type Audio struct {
	Data []byte
	Type string // type MIME sans paramètres, ex. audio/webm
}

// Transcript est ce que le fournisseur a entendu.
type Transcript struct {
	Text string
	// Doubtful : le fournisseur doute de sa transcription (FR-016). Jamais vrai quand rien
	// n'a été entendu : un silence se redemande, il ne part pas en revue.
	Doubtful bool
}

// Transcriber est le port (pattern Strategy) que chaque fournisseur implémente.
type Transcriber interface {
	// Transcribe retourne le texte entendu ; vide si rien n'est audible. L'erreur
	// ne contient ni l'audio ni la réponse du fournisseur.
	Transcribe(ctx context.Context, audio Audio) (Transcript, error)
}

// Settings décrit la connexion à un fournisseur.
type Settings struct {
	BaseURL string
	Model   string
	APIKey  string // vide pour un serveur local
}
