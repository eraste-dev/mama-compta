// Package assistant répond aux questions générales d'une commerçante (ADR-008, FR-043).
package assistant

import "context"

// Turn est un échange déjà fait dans la conversation : Author vaut « merchant » ou « assistant ».
type Turn struct{ Author, Text string }

// Request est ce que l'assistant reçoit : la question, les derniers échanges, et les textes d'aide retrouvés
// pour elle (base d'aide locale, ADR-008). Rien d'autre : jamais le journal ni un identifiant.
type Request struct {
	Question string
	History  []Turn
	Help     []string
}

// Assistant répond en langage naturel. Il ne reçoit jamais le journal ni un identifiant : seulement les derniers échanges de la même conversation et la question.
// Il ne peut rien écrire dans la comptabilité (FR-007).
//
// Pattern : Strategy (le fournisseur se change depuis le back-office).
type Assistant interface {
	Reply(ctx context.Context, request Request) (string, error)
}

// Settings sont les réglages d'un fournisseur compatible OpenAI.
type Settings struct {
	BaseURL         string
	Model           string
	APIKey          string // vide pour un serveur local
	ReasoningEffort string
}
