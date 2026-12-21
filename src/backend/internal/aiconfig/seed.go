package aiconfig

import (
	"context"

	"mamancompta/internal/config"
)

// Seed remplit la configuration au premier démarrage à partir du fichier ai.yaml : un fournisseur et un modèle par
// entrée, et la liste de chaque action (le fournisseur actif du fichier). Ensuite la base fait foi : le fichier n'est
// plus relu. Sans effet si des fournisseurs existent déjà. La conversation générale reprend le modèle de
// compréhension s'il reste sur la machine.
func (s *Service) Seed(ctx context.Context, cfg config.Config) error {
	if err := s.seedTypes(ctx); err != nil {
		return err
	}
	existing, err := s.d.Repo.Providers(ctx)
	if err != nil || len(existing) > 0 {
		return err
	}
	chains := map[Action][]string{}
	for _, role := range []struct {
		name string
		kind Kind
		acts []Action
	}{
		{config.RoleLLM, KindText, []Action{Understanding, Chat}},
		{config.RoleSTT, KindSpeech, []Action{Transcription}},
	} {
		for _, entry := range cfg.Catalog[role.name] {
			modelID, err := s.seedEntry(ctx, entry, role.kind)
			if err != nil {
				return err
			}
			if cfg.Active[role.name] != entry.Name {
				continue
			}
			for _, action := range role.acts {
				if info, _ := InfoOf(action); !info.LocalOnly || !entry.ExternalData {
					chains[action] = append(chains[action], modelID)
				}
			}
		}
	}
	for action, ids := range chains {
		if err := s.d.Repo.SetChain(ctx, action, ids); err != nil {
			return err
		}
	}
	return nil
}

// seedEntry crée le fournisseur et le modèle d'une entrée du fichier ; le nom du fournisseur reste unique.
func (s *Service) seedEntry(ctx context.Context, entry config.Provider, kind Kind) (string, error) {
	name := entry.Name
	taken, err := s.d.Repo.Providers(ctx)
	if err != nil {
		return "", err
	}
	for _, p := range taken {
		if p.Name == name {
			name += "-" + string(kind)
		}
	}
	provider := Provider{ID: newID(), Name: name, Type: "openai_compatible", BaseURL: entry.BaseURL,
		APIKeyEnv: entry.APIKeyEnv, ExternalData: entry.ExternalData}
	if err := s.d.Repo.SaveProvider(ctx, provider); err != nil {
		return "", err
	}
	model := Model{ID: newID(), ProviderID: provider.ID, Name: entry.Model, Kind: kind, ReasoningEffort: entry.ReasoningEffort,
		CreatedAt: s.d.Now().UTC()}
	return model.ID, s.d.Repo.SaveModel(ctx, model)
}
