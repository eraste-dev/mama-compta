// Package aiconfig conserve et applique la configuration des fournisseurs d'IA (FR-042, FR-043) : des
// fournisseurs (adaptateur, adresse, clé par variable d'environnement), des modèles rattachés à un fournisseur, et,
// pour chaque action, une liste ordonnée de modèles : le premier sert, les suivants prennent le relais.
package aiconfig

import (
	"context"
	"errors"
	"time"
)

// Action est ce que l'application demande à une IA. Une action n'accepte que des modèles de son genre.
type Action string

// Les actions connues. Le choix des fournisseurs de chacune se fait au back-office.
const (
	Understanding Action = "understanding" // lire une phrase de commerçante (ADR-007)
	Chat          Action = "chat"          // conversation générale (ADR-008)
	Help          Action = "help"          // base d'aide : vecteurs des textes d'aide (ADR-008)
	Transcription Action = "transcription"
)

// Kind est le genre d'un modèle : ce qu'il sait faire.
type Kind string

// Les genres de modèles.
const (
	KindText      Kind = "text"      // dialogue (compréhension, conversation)
	KindEmbedding Kind = "embedding" // vecteurs
	KindSpeech    Kind = "speech"    // voix vers texte
)

// ActionInfo décrit une action : son genre de modèle et si elle exige des données qui restent sur la machine.
type ActionInfo struct {
	Action    Action `json:"action"`
	Kind      Kind   `json:"kind"`
	LocalOnly bool   `json:"localOnly"` // FR-043 : conversation générale et base d'aide, jamais hors de la machine
}

// Actions donne l'ordre d'affichage.
var Actions = []ActionInfo{
	{Understanding, KindText, false},
	{Chat, KindText, true},
	{Help, KindEmbedding, true},
	{Transcription, KindSpeech, false},
}

// InfoOf retourne la description d'une action ; faux si elle est inconnue.
func InfoOf(action Action) (ActionInfo, bool) {
	for _, info := range Actions {
		if info.Action == action {
			return info, true
		}
	}
	return ActionInfo{}, false
}

// Provider est un fournisseur : un adaptateur, une adresse et le NOM de la variable qui contient la clé.
// La clé elle-même n'est ni saisie ni conservée (FR-042).
type Provider struct {
	ID           string
	Name         string
	Type         string // « openai_compatible », le seul adaptateur écrit à ce jour
	BaseURL      string
	APIKeyEnv    string
	ExternalData bool // les phrases quittent la machine
	// KeySealed est la clé d'API chiffrée (FR-042, NFR-005), vide si aucune. Elle ne sort jamais du serveur : ni la vue,
	// ni l'API, ni le journal ne la portent, et elle ne s'imprime pas (voir String).
	KeySealed string
}

// String ne montre pas la clé scellée : un Provider peut finir dans un message d'erreur ou un journal.
func (p Provider) String() string { return "fournisseur " + p.Name }

// Model est un modèle d'un fournisseur ; TestedAt est nul tant qu'il n'a pas réussi un test depuis sa dernière modification.
type Model struct {
	ID              string
	ProviderID      string
	Name            string
	Kind            Kind
	ReasoningEffort string
	TestedAt        time.Time
	// LatencyMs est la vitesse de réponse du dernier test réussi.
	LatencyMs int64
	// CreatedAt : quand le modèle a été ajouté ; nul pour un modèle antérieur à cette date. Une modification ne la change pas.
	CreatedAt time.Time
}

// Repository est le port de stockage (pattern Repository).
type Repository interface {
	Providers(ctx context.Context) ([]Provider, error)
	// SaveProvider ne touche jamais à la clé scellée : SetProviderKey seule l'écrit (« » la retire).
	SaveProvider(ctx context.Context, provider Provider) error
	SetProviderKey(ctx context.Context, providerID, sealed string) error
	DeleteProvider(ctx context.Context, id string) error // supprime aussi ses modèles
	Models(ctx context.Context) ([]Model, error)
	SaveModel(ctx context.Context, model Model) error
	DeleteModel(ctx context.Context, id string) error
	// MarkTested note un test réussi ; ResetTests remet à zéro les tests d'un fournisseur (ou de tous si vide).
	MarkTested(ctx context.Context, modelID string, at time.Time, latencyMs int64) error
	ResetTests(ctx context.Context, providerID string) error
	// Chain donne les identifiants de modèles d'une action, premier en tête ; SetChain la remplace d'un coup.
	// ProviderTypes donne les modèles de fournisseurs dans l'ordre ; AddMissingProviderTypes n'ajoute que ceux dont
	// l'identifiant manque et ne modifie jamais un type existant.
	ProviderTypes(ctx context.Context) ([]ProviderType, error)
	AddMissingProviderTypes(ctx context.Context, types []ProviderType) error
	Chain(ctx context.Context, action Action) ([]string, error)
	SetChain(ctx context.Context, action Action, modelIDs []string) error
}

// Refus d'une demande, à traduire en code HTTP par la couche web.
var (
	ErrUnknownAction   = errors.New("action inconnue")
	ErrKeyStorageOff   = errors.New("la saisie des clés n'est pas activée sur ce serveur")
	ErrUnreachable     = errors.New("fournisseur injoignable")
	ErrNoList          = errors.New("liste des modèles non disponible")
	ErrUnknownProvider = errors.New("fournisseur inconnu")
	ErrUnknownModel    = errors.New("modèle inconnu")
	ErrInvalidName     = errors.New("nom invalide")
	ErrInvalidAddress  = errors.New("adresse refusée")
	ErrInvalidSetting  = errors.New("réglage invalide")
	ErrInUse           = errors.New("utilisé par une action")
	ErrNotTested       = errors.New("modèle non testé récemment")
	ErrKeyMissing      = errors.New("variable d'environnement de la clé introuvable")
	ErrConsentRequired = errors.New("accord requis : les phrases quittent la machine")
	ErrLocalOnly       = errors.New("cette action n'accepte que des données qui restent sur la machine")
	ErrWrongKind       = errors.New("ce modèle ne convient pas à cette action")
	ErrDuplicate       = errors.New("déjà dans la liste ou nom déjà pris")
	ErrNoProbe         = errors.New("test non disponible pour ce genre de modèle")
)

// testValidity : durée pendant laquelle un test réussi autorise l'ajout du modèle à une liste.
const testValidity = 15 * time.Minute

// TestResult est le résultat d'un test (FR-030).
type TestResult struct {
	OK        bool   `json:"ok"`
	LatencyMs int64  `json:"latencyMs"`
	Detail    string `json:"detail"` // ok, unreachable, unexpected
}
