package aiconfig

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"mamancompta/internal/config"
)

// Probe teste un modèle avec une phrase, un texte ou un son fictifs. L'erreur ne contient ni clé ni contenu.
// Injectée à l'assemblage pour ne pas lier ce paquet aux adaptateurs (principe D de SOLID).
type Probe func(ctx context.Context, kind Kind, provider config.Provider) error

// ProviderRef est ce qu'il faut pour interroger un fournisseur : l'adresse et la clé déjà lue dans l'environnement.
type ProviderRef struct{ BaseURL, APIKey string }

// Sealer chiffre et déchiffre les clés d'API gardées en base. Injecté à l'assemblage (principe D de SOLID) ;
// sans lui, aucune clé ne peut être saisie.
type Sealer interface {
	Seal(plain string) (string, error)
	Open(sealed string) (string, error)
}

// Apply met en service la chaîne d'une action, sans redémarrage ; une chaîne vide désactive l'action.
type Apply func(action Action, chain []config.Provider)

// ErrUnexpected est retourné par une sonde dont le fournisseur répond, mais à côté.
var ErrUnexpected = errors.New("réponse inattendue")

// Event est une ligne du journal d'audit (FR-031) : aucun champ ne peut porter une clé, une adresse ou une phrase.
type Event struct {
	At     time.Time
	Actor  string
	Action string // provider_save, provider_delete, model_save, model_delete, test, chain_set
	Target string // nom validé du fournisseur, du modèle ou de l'action
	Result string // ok, failed, refused
	Detail string // code court
}

// Auditor écrit le journal d'audit ; il refuse l'écriture si la trace est impossible.
type Auditor interface{ Record(Event) error }

// Deps regroupe ce dont le service a besoin.
type Deps struct {
	Repo   Repository
	Getenv func(string) string
	Probe  Probe
	Sealer Sealer // facultatif : sans lui, la saisie des clés est désactivée (FR-042)
	List   Lister // facultatif : sans lui, pas de liste de modèles à choisir
	Apply  Apply
	Audit  Auditor
	Now    func() time.Time
}

// Service applique les choix de l'administrateur (FR-042, FR-043, FR-030, FR-031).
//
// Pattern : Facade au-dessus du dépôt, des sondes et du changement à chaud.
type Service struct {
	mu sync.Mutex
	d  Deps
}

// NewService crée le service ; Now vaut time.Now si nil.
func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{d: d}
}

// Start applique au démarrage la chaîne de chaque action.
func (s *Service) Start(ctx context.Context) error {
	for _, info := range Actions {
		if err := s.applyAction(ctx, info.Action); err != nil {
			return err
		}
	}
	return nil
}

// applyAction résout la chaîne d'une action et la met en service. Un modèle dont la clé manque est ignoré (signalé).
func (s *Service) applyAction(ctx context.Context, action Action) error {
	ids, err := s.d.Repo.Chain(ctx, action)
	if err != nil {
		return err
	}
	providers, models, err := s.index(ctx)
	if err != nil {
		return err
	}
	var chain []config.Provider
	for _, id := range ids {
		model, ok := models[id]
		if !ok {
			continue
		}
		resolved := s.resolve(providers[model.ProviderID], model)
		if resolved.KeyMissing {
			slog.Warn("modèle ignoré : variable de clé vide", "action", action, "model", model.Name)
			continue
		}
		chain = append(chain, resolved)
	}
	s.d.Apply(action, chain)
	return nil
}

// resolve construit le fournisseur utilisable par les adaptateurs : la clé est lue dans l'environnement, à l'instant.
func (s *Service) resolve(p Provider, m Model) config.Provider {
	resolved := config.Provider{Name: p.Name, BaseURL: p.BaseURL, Model: m.Name, ReasoningEffort: m.ReasoningEffort,
		ExternalData: p.ExternalData, APIKeyEnv: p.APIKeyEnv}
	switch {
	case p.KeySealed != "":
		// La clé saisie prime sur la variable. Illisible (autre clé maître, base modifiée) : le modèle est ignoré, signalé.
		if key, err := s.openKey(p.KeySealed); err == nil {
			resolved.APIKey = key
		} else {
			resolved.KeyMissing = true
		}
	case p.APIKeyEnv != "":
		resolved.APIKey = s.d.Getenv(p.APIKeyEnv)
		resolved.KeyMissing = resolved.APIKey == ""
	}
	return resolved
}

// openKey déchiffre une clé gardée en base ; l'erreur ne contient jamais la valeur.
func (s *Service) openKey(sealed string) (string, error) {
	if s.d.Sealer == nil {
		return "", ErrKeyStorageOff
	}
	return s.d.Sealer.Open(sealed)
}

// index charge fournisseurs et modèles, par identifiant.
func (s *Service) index(ctx context.Context) (map[string]Provider, map[string]Model, error) {
	providers, err := s.d.Repo.Providers(ctx)
	if err != nil {
		return nil, nil, err
	}
	models, err := s.d.Repo.Models(ctx)
	if err != nil {
		return nil, nil, err
	}
	byProvider := make(map[string]Provider, len(providers))
	for _, p := range providers {
		byProvider[p.ID] = p
	}
	byModel := make(map[string]Model, len(models))
	for _, m := range models {
		byModel[m.ID] = m
	}
	return byProvider, byModel, nil
}

// newID retourne un identifiant aléatoire en minuscules.
func newID() string { return strings.ToLower(rand.Text())[:16] }

// record journalise ; sans trace, pas de changement (FR-031).
func (s *Service) record(actor, action, target, result, detail string) error {
	return s.d.Audit.Record(Event{At: s.d.Now(), Actor: actor, Action: action, Target: target, Result: result, Detail: detail})
}

// refuse journalise un refus et retourne l'erreur d'origine.
func (s *Service) refuse(actor, action, target string, err error) error {
	if recordErr := s.record(actor, action, target, "refused", reasonOf(err)); recordErr != nil {
		return errors.Join(err, recordErr)
	}
	return err
}

var reasons = []struct {
	err  error
	code string
}{
	{ErrUnknownAction, "unknown_action"}, {ErrUnknownProvider, "unknown_provider"}, {ErrUnknownModel, "unknown_model"},
	{ErrInvalidName, "invalid_name"}, {ErrInvalidAddress, "invalid_address"}, {ErrInvalidSetting, "invalid_setting"},
	{ErrInUse, "in_use"}, {ErrNotTested, "not_tested"}, {ErrKeyMissing, "key_missing"},
	{ErrConsentRequired, "consent_required"}, {ErrLocalOnly, "local_only"}, {ErrWrongKind, "wrong_kind"},
	{ErrDuplicate, "duplicate"},
}

// reasonOf donne le code court d'un refus, jamais un texte libre.
func reasonOf(err error) string {
	for _, r := range reasons {
		if errors.Is(err, r.err) {
			return r.code
		}
	}
	return "error"
}
