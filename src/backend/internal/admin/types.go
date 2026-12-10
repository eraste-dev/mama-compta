package admin

import (
	"context"
	"errors"
	"time"

	"mamancompta/internal/config"
)

const testValidity = 15 * time.Minute // durée pendant laquelle un test réussi autorise l'activation

// Refus d'une demande, à traduire en code HTTP par la couche web.
var (
	ErrUnknownProvider = errors.New("fournisseur inconnu")
	ErrKeyMissing      = errors.New("clé manquante dans l'environnement")
	ErrNotTested       = errors.New("fournisseur non testé récemment")
	ErrConsentRequired = errors.New("accord requis : les phrases quittent la machine")
	// ErrUnexpected est retourné par une sonde dont le fournisseur répond, mais à côté.
	ErrUnexpected = errors.New("réponse inattendue")
)

// Probe teste un fournisseur avec une phrase ou un son fictifs. L'erreur ne contient
// ni clé ni contenu. Elle est injectée à l'assemblage pour ne pas lier ce paquet aux
// adaptateurs (principe D de SOLID).
type Probe func(ctx context.Context, role string, provider config.Provider) error

// Apply met en service un fournisseur sans redémarrage ; nil désigne « sans IA ».
type Apply func(role string, provider *config.Provider)

// Deps regroupe ce dont le service a besoin.
type Deps struct {
	Config       config.Config
	SettingsPath string // vide : le choix ne survit pas au redémarrage
	Audit        *Audit
	Probe        Probe
	Apply        Apply
	Now          func() time.Time
}

// Activation est la demande de changer de fournisseur.
type Activation struct {
	Role                string
	Name                string
	AcceptsExternalData bool
}

// TestResult est le résultat d'un test (FR-030).
type TestResult struct {
	OK        bool   `json:"ok"`
	LatencyMs int64  `json:"latencyMs"`
	Detail    string `json:"detail"` // ok, unreachable, unexpected
}

// ProviderView décrit un fournisseur à l'écran ; il ne porte ni clé ni adresse complète.
type ProviderView struct {
	Name         string     `json:"name"`
	Model        string     `json:"model"`
	Host         string     `json:"host"`
	ExternalData bool       `json:"externalData"`
	KeyMissing   bool       `json:"keyMissing"`
	Active       bool       `json:"active"`
	TestedAt     *time.Time `json:"testedAt"` // nil : pas de test valide
}

// RoleView regroupe les fournisseurs d'un rôle.
type RoleView struct {
	Role      string         `json:"role"`
	Active    string         `json:"active"`
	Providers []ProviderView `json:"providers"`
}
