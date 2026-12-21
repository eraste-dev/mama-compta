package aiconfig

import (
	"cmp"
	"context"
	"net/url"
	"slices"
	"time"
)

// View est ce que le back-office affiche : les fournisseurs avec leurs modèles, et la liste de chaque action.
type View struct {
	Providers []ProviderView `json:"providers"`
	Actions   []ActionView   `json:"actions"`
	// Types : les modèles de fournisseurs du formulaire (adresse, variable de clé, sortie des données).
	Types []ProviderType `json:"types"`
	// KeyStorage : la saisie des clés est possible (clé maître présente). Faux : le champ est désactivé.
	KeyStorage bool `json:"keyStorage"`
}

// ProviderView décrit un fournisseur ; la clé n'existe pas ici, seulement le nom de sa variable.
type ProviderView struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Type         string      `json:"type"`
	BaseURL      string      `json:"baseUrl"`
	Host         string      `json:"host"`
	APIKeyEnv    string      `json:"apiKeyEnv"`
	HasKey       bool        `json:"hasKey"` // une clé est enregistrée ; sa valeur n'existe nulle part dans la vue
	KeyMissing   bool        `json:"keyMissing"`
	ExternalData bool        `json:"externalData"`
	Models       []ModelView `json:"models"`
}

// ModelView décrit un modèle ; TestedAt est nul sans test valide.
type ModelView struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Kind            Kind       `json:"kind"`
	ReasoningEffort string     `json:"reasoningEffort"`
	TestedAt        *time.Time `json:"testedAt"`
	LatencyMs       int64      `json:"latencyMs"`
	// TestFresh : le test est assez récent pour ajouter le modèle à une action (sinon à refaire).
	TestFresh bool `json:"testFresh"`
	// CreatedAt : quand le modèle a été ajouté ; nul pour un modèle ancien.
	CreatedAt *time.Time `json:"createdAt"`
}

// ActionView décrit une action et sa liste ordonnée.
type ActionView struct {
	ActionInfo
	Chain []ChainItem `json:"chain"`
}

// ChainItem est un modèle dans la liste d'une action.
type ChainItem struct {
	ModelID      string `json:"modelId"`
	ModelName    string `json:"modelName"`
	ProviderName string `json:"providerName"`
	ExternalData bool   `json:"externalData"`
}

// View compose l'écran, fournisseurs et modèles triés par nom.
func (s *Service) View(ctx context.Context) (View, error) {
	providers, models, err := s.index(ctx)
	if err != nil {
		return View{}, err
	}
	types, err := s.d.Repo.ProviderTypes(ctx)
	if err != nil {
		return View{}, err
	}
	view := View{Providers: []ProviderView{}, Actions: []ActionView{}, Types: types, KeyStorage: s.d.Sealer != nil}
	if view.Types == nil {
		view.Types = []ProviderType{}
	}
	for _, p := range providers {
		view.Providers = append(view.Providers, s.providerView(p, models))
	}
	slices.SortFunc(view.Providers, func(a, b ProviderView) int { return cmp.Compare(a.Name, b.Name) })
	for _, info := range Actions {
		ids, err := s.d.Repo.Chain(ctx, info.Action)
		if err != nil {
			return View{}, err
		}
		action := ActionView{ActionInfo: info, Chain: []ChainItem{}}
		for _, id := range ids {
			if m, ok := models[id]; ok {
				p := providers[m.ProviderID]
				action.Chain = append(action.Chain, ChainItem{ModelID: id, ModelName: m.Name, ProviderName: p.Name, ExternalData: p.ExternalData})
			}
		}
		view.Actions = append(view.Actions, action)
	}
	return view, nil
}

func (s *Service) providerView(p Provider, models map[string]Model) ProviderView {
	host := ""
	if address, err := url.Parse(p.BaseURL); err == nil {
		host = address.Hostname()
	}
	view := ProviderView{ID: p.ID, Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, Host: host, APIKeyEnv: p.APIKeyEnv, HasKey: p.KeySealed != "",
		KeyMissing: p.KeySealed == "" && p.APIKeyEnv != "" && s.d.Getenv(p.APIKeyEnv) == "", ExternalData: p.ExternalData, Models: []ModelView{}}
	for _, m := range models {
		if m.ProviderID != p.ID {
			continue
		}
		item := ModelView{ID: m.ID, Name: m.Name, Kind: m.Kind, ReasoningEffort: m.ReasoningEffort}
		if !m.CreatedAt.IsZero() {
			created := m.CreatedAt
			item.CreatedAt = &created
		}
		if !m.TestedAt.IsZero() { // le dernier test reste montré, même ancien
			tested := m.TestedAt
			item.TestedAt = &tested
			item.LatencyMs = m.LatencyMs
			item.TestFresh = validTest(m, s.d.Now())
		}
		view.Models = append(view.Models, item)
	}
	slices.SortFunc(view.Models, func(a, b ModelView) int { return cmp.Compare(a.Name, b.Name) })
	return view
}
