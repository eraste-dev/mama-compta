package httpapi

import (
	"context"
	"time"

	"mamancompta/internal/admin"
	"mamancompta/internal/conversation"
	"mamancompta/internal/digest"
	"mamancompta/internal/reporting"
	"mamancompta/internal/review"
	"mamancompta/internal/speech"
)

// Dialogue est ce que l'API attend de la conversation : quatre gestes, pas le moteur entier.
// Le moteur la satisfait ; un faux la remplace dans les tests (principes D et I de SOLID).
//
// Pattern : Port (côté consommateur).
type Dialogue interface {
	Handle(ctx context.Context, msg conversation.Message) (string, error)
	Expectation(merchantID string) conversation.Expectation
	Books(ctx context.Context, merchantID string) (reporting.Books, error)
}

var _ Dialogue = (*conversation.Engine)(nil)

// Administration est ce que l'API attend du back-office (principes D et I de SOLID).
//
// Pattern : Port (côté consommateur), satisfait par *admin.Backoffice.
type Administration interface {
	Login(user, password string) (string, error)
	Logout(token string) error
	Actor(token string) (string, bool)
	Providers() []admin.RoleView
	Test(ctx context.Context, role, name, actor string) (admin.TestResult, error)
	Activate(ctx context.Context, req admin.Activation, actor string) error
	Events() []admin.Event
}

var _ Administration = (*admin.Backoffice)(nil)

// Reviews est ce que l'API attend de la file de revue humaine (FR-016, FR-020, FR-021).
//
// Pattern : Port (côté consommateur), satisfait par *review.Queue.
type Reviews interface {
	Pending() []review.Item
	Resolve(ctx context.Context, id, corrected, actor string) error
	Reject(ctx context.Context, id, actor string) error
}

var _ Reviews = (*review.Queue)(nil)

// Outbox est ce que l'API attend de la boîte d'envoi.
//
// Pattern : Port (côté consommateur), satisfait par *digest.Mailbox.
type Outbox interface {
	Messages(merchantID string) []digest.Outgoing
}

var _ Outbox = (*digest.Mailbox)(nil)

// Config regroupe ce dont le routeur a besoin.
type Config struct {
	Engine    Dialogue
	Now       func() time.Time
	StaticDir string // interface compilée ; vide : aucune
	// Administration est facultative ; nil : pas de back-office, ses adresses répondent 404.
	Administration Administration
	// Reviews est facultative et n'a de sens qu'avec le back-office : sans l'un des deux,
	// ses adresses répondent 404.
	Reviews Reviews
	// Outbox est facultative : les messages envoyés par le système, dont le bilan du soir (FR-032).
	// nil : l'adresse répond 404.
	Outbox Outbox
	// Transcriber est facultatif ; nil : la voix répond « non configurée ».
	Transcriber speech.Transcriber
}

// messageRequest est le corps de POST /api/messages (voir openapi.yaml).
type messageRequest struct {
	MerchantID string `json:"merchantId" binding:"required"`
	MessageID  string `json:"messageId" binding:"required,max=64"`
	Text       string `json:"text" binding:"required,max=500"`
	Doubtful   bool   `json:"doubtful"` // FR-016 : la transcription doute d'elle-même
}

type entryView struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Amount     int64     `json:"amount"`
	Label      string    `json:"label"`
	RecordedAt time.Time `json:"recordedAt"`
	// OccurredOn est le jour de l'opération (AAAA-MM-JJ), distinct du jour d'enregistrement (FR-033).
	OccurredOn   string `json:"occurredOn"`
	Estimated    bool   `json:"estimated"`
	Pending      bool   `json:"pending"` // à crédit (FR-034)
	Counterparty string `json:"counterparty"`
	Left         int64  `json:"left"` // reste à encaisser ou à payer, zéro si réglé ou comptant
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
	// ToCollect et ToPay : ce qui reste dû, toutes dates confondues (FR-034).
	ToCollect int64 `json:"toCollect"`
	ToPay     int64 `json:"toPay"`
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
	Text     string `json:"text"`
	Doubtful bool   `json:"doubtful"` // FR-016 : la conversation décide de la revue
}
