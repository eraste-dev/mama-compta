package httpapi

import (
	"time"

	"mamancompta/internal/conversation"
	"mamancompta/internal/speech"
)

// Config regroupe ce dont le routeur a besoin.
type Config struct {
	Engine    *conversation.Engine
	Now       func() time.Time
	StaticDir string // interface compilée ; vide : aucune
	// Transcriber est facultatif ; nil : la voix répond « non configurée ».
	Transcriber speech.Transcriber
}

// messageRequest est le corps de POST /api/messages (voir openapi.yaml).
type messageRequest struct {
	MerchantID string `json:"merchantId" binding:"required"`
	MessageID  string `json:"messageId" binding:"required,max=64"`
	Text       string `json:"text" binding:"required,max=500"`
}

type entryView struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Amount     int64     `json:"amount"`
	Label      string    `json:"label"`
	RecordedAt time.Time `json:"recordedAt"`
}

type resultView struct {
	Net     int64 `json:"net"`
	HasData bool  `json:"hasData"`
}

type journalView struct {
	Entries []entryView `json:"entries"`
	Day     resultView  `json:"day"`
	Week    resultView  `json:"week"`
	Month   resultView  `json:"month"`
}

// replyView est la réponse de POST /api/messages.
type replyView struct {
	Reply    string        `json:"reply"`
	Expects  string        `json:"expects"`
	Proposal *proposalView `json:"proposal"`
}

type proposalView struct {
	Kind   string `json:"kind"`
	Amount int64  `json:"amount"`
}

// transcriptionView est la réponse de POST /api/transcriptions.
type transcriptionView struct {
	Text string `json:"text"`
}
