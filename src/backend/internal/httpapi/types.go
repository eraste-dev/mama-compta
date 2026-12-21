package httpapi

import (
	"context"
	"time"

	"mamancompta/internal/account"
	"mamancompta/internal/activity"
	"mamancompta/internal/admin"
	"mamancompta/internal/chat"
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

// Activity est ce que l'API attend du journal d'logs (FR-044).
//
// Pattern : Port (côté consommateur), satisfait par *activity.Service.
type Activity interface {
	Recent(ctx context.Context, filter activity.Filter) ([]activity.Event, error)
	Clear(ctx context.Context, actor string) error
}

var _ Activity = (*activity.Service)(nil)

// Outbox est ce que l'API attend de la boîte d'envoi.
//
// Pattern : Port (côté consommateur), satisfait par *digest.Mailbox.
type Outbox interface {
	Messages(merchantID string) []digest.Outgoing
}

var _ Outbox = (*digest.Mailbox)(nil)

// Registry délivre et reconnaît les identifiants de commerçantes (ADR-006) : sans compte, l'identifiant
// aléatoire remis au navigateur est la seule clé d'accès aux données.
//
// Pattern : Port (côté consommateur), satisfait par *sqlstore.Registry.
type Registry interface {
	Issue(ctx context.Context) (string, error)
	Exists(ctx context.Context, id string) (bool, error)
}

// Accounts est ce que l'API attend du service de comptes (FR-037, FR-038).
//
// Pattern : Port (côté consommateur), satisfait par *account.Service.
type Accounts interface {
	Register(ctx context.Context, req account.Registration) error
	Login(ctx context.Context, req account.Credentials) (string, error)
	List(ctx context.Context) ([]account.View, error)
	Block(ctx context.Context, ref string, blocked bool, actor string) error
}

var _ Accounts = (*account.Service)(nil)

// Chats est ce que l'API attend du service de conversations (FR-039).
//
// Pattern : Port (côté consommateur), satisfait par *chat.Service.
type Chats interface {
	Said(ctx context.Context, merchantID, chatID, text string) error
	Replied(ctx context.Context, merchantID, chatID, text string) error
	List(ctx context.Context, merchantID string) ([]chat.Chat, error)
	Open(ctx context.Context, merchantID, chatID string) ([]chat.Line, error)
	Recent(ctx context.Context, merchantID, chatID string, limit int) ([]chat.Line, error)
	Rename(ctx context.Context, merchantID, chatID, title string) error
	Pin(ctx context.Context, merchantID, chatID string, pinned bool) error
	Delete(ctx context.Context, merchantID, chatID string) error
}

var _ Chats = (*chat.Service)(nil)

// Config regroupe ce dont le routeur a besoin.
type Config struct {
	Engine    Dialogue
	Now       func() time.Time
	StaticDir string // interface compilée ; vide : aucune
	// Administration est facultative ; nil : pas de back-office, ses adresses répondent 404.
	Administration Administration
	// AIConfig est facultatif et n'a de sens qu'avec le back-office : fournisseurs et modèles d'IA (FR-042, FR-043).
	AIConfig AIConfig
	// Reviews est facultative et n'a de sens qu'avec le back-office : sans l'un des deux,
	// ses adresses répondent 404.
	Reviews Reviews
	// Activity est facultatif et n'a de sens qu'avec le back-office : l'activité des appels à l'IA (FR-044).
	Activity Activity
	// Outbox est facultative : les messages envoyés par le système, dont le bilan du soir (FR-032).
	// nil : l'adresse répond 404.
	Outbox Outbox
	// Registry est facultatif. Avec lui, seuls les identifiants délivrés sont reconnus ; sans lui,
	// tout identifiant bien formé est accepté (démonstration locale sans base).
	Registry Registry
	// Accounts est facultatif : sans lui, la création de compte et la connexion répondent 404.
	Accounts Accounts
	// Chats est facultatif : sans lui, la liste des conversations répond 404 et rien n'est conservé.
	Chats Chats
	// Transcriber est facultatif ; nil : la voix répond « non configurée ».
	Transcriber speech.Transcriber
}

// messageRequest est le corps de POST /api/messages (voir openapi.yaml).
type messageRequest struct {
	MerchantID string `json:"merchantId" binding:"required"`
	MessageID  string `json:"messageId" binding:"required,max=64"`
	Text       string `json:"text" binding:"required,max=500"`
	Doubtful   bool   `json:"doubtful"`                          // FR-016 : la transcription doute d'elle-même
	ChatID     string `json:"chatId" binding:"omitempty,max=64"` // FR-039 : conversation où ranger l'échange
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
