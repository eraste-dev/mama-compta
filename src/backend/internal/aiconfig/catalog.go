package aiconfig

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// maxListedModels borne la liste rendue à l'interface : un fournisseur comme OpenRouter en annonce des centaines.
const maxListedModels = 500

// ProviderType est un modèle de fournisseur proposé au formulaire : il préremplit l'adresse, le nom de la variable de
// clé et la sortie des données. Ce n'est qu'une suggestion : le serveur revalide tout à l'enregistrement (FR-042).
type ProviderType struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	BaseURL      string `json:"baseUrl"`
	APIKeyEnv    string `json:"apiKeyEnv"`
	ExternalData bool   `json:"externalData"`
	Position     int    `json:"-"` // ordre d'affichage ; reprend l'ordre du fichier de départ
}

//go:embed providertypes.json
var rawTypes []byte

// DefaultProviderTypes lit les types livrés avec le programme. Un fichier illisible est une erreur de construction.
func DefaultProviderTypes() []ProviderType {
	var list []ProviderType
	if err := json.Unmarshal(rawTypes, &list); err != nil {
		panic(fmt.Sprintf("types de fournisseurs illisibles : %v", err))
	}
	for i := range list {
		list[i].Position = i
	}
	return list
}

// seedTypes ajoute les types manquants (repérés par leur identifiant) sans jamais toucher à un type existant :
// une correction faite en base survit aux mises à jour, et un nouveau type livré apparaît tout seul.
func (s *Service) seedTypes(ctx context.Context) error {
	return s.d.Repo.AddMissingProviderTypes(ctx, DefaultProviderTypes())
}

// Lister demande à un fournisseur la liste de ses modèles. L'erreur ne contient ni clé ni contenu.
// Injectée à l'assemblage, comme Probe (principe D de SOLID).
type Lister func(ctx context.Context, provider ProviderRef) ([]string, error)

// AvailableModels liste les modèles qu'un fournisseur annonce, pour les choisir au lieu de les taper. Seuls des noms
// valides sont gardés, sans doublon, triés, au plus maxListedModels. Erreurs : ErrUnknownProvider, ErrKeyMissing,
// ErrUnreachable, ErrNoList.
func (s *Service) AvailableModels(ctx context.Context, providerID string) ([]string, error) {
	providers, _, err := s.index(ctx)
	if err != nil {
		return nil, err
	}
	p, ok := providers[providerID]
	if !ok {
		return nil, ErrUnknownProvider
	}
	if s.d.List == nil {
		return nil, ErrNoList
	}
	resolved := s.resolve(p, Model{})
	if resolved.KeyMissing {
		return nil, ErrKeyMissing
	}
	names, err := s.d.List(ctx, ProviderRef{BaseURL: resolved.BaseURL, APIKey: resolved.APIKey})
	if err != nil {
		return nil, err
	}
	return cleanNames(names), nil
}

// cleanNames ne garde que les noms qu'on accepterait à l'enregistrement.
func cleanNames(names []string) []string {
	seen := make(map[string]bool, len(names))
	out := make([]string, 0, len(names))
	for _, n := range names {
		if n = strings.TrimSpace(n); modelName.MatchString(n) && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	slices.Sort(out)
	if len(out) > maxListedModels {
		out = out[:maxListedModels]
	}
	return out
}
