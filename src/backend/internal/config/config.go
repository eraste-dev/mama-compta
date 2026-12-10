package config

import (
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
)

// Load lit le fichier désigné ; chemin vide : règles seules. getenv fournit les
// secrets. Erreur : fichier illisible ou réglage refusé, à traiter comme fatale.
func Load(path string, getenv func(string) string) (Config, error) {
	if path == "" {
		return Config{Active: map[string]string{RoleLLM: Rules, RoleSTT: Rules}}, nil
	}
	data, err := os.ReadFile(path) //nolint:gosec // chemin choisi par l'exploitant, jamais par un client
	if err != nil {
		return Config{}, fmt.Errorf("configuration illisible : %w", err)
	}
	return parse(data, getenv)
}

// parse refuse tout champ inconnu, ce qui interdit d'écrire une clé dans le fichier.
func parse(data []byte, getenv func(string) string) (Config, error) {
	var f file
	if err := yaml.UnmarshalWithOptions(data, &f, yaml.Strict()); err != nil {
		return Config{}, fmt.Errorf("configuration invalide : %w", err)
	}
	llm, err := resolve(f.LLM, getenv)
	if err != nil {
		return Config{}, fmt.Errorf("llm : %w", err)
	}
	stt, err := resolve(f.STT, getenv)
	if err != nil {
		return Config{}, fmt.Errorf("stt : %w", err)
	}
	return Config{
		Provider: llm, STT: stt,
		Catalog: map[string][]Provider{RoleLLM: catalogOf(f.LLM, getenv), RoleSTT: catalogOf(f.STT, getenv)},
		Active:  map[string]string{RoleLLM: activeName(f.LLM), RoleSTT: activeName(f.STT)},
	}, nil
}

// resolve valide le fournisseur actif d'un rôle ; nil si le rôle est désactivé.
func resolve(s section, getenv func(string) string) (*Provider, error) {
	name := s.Active
	if name == "" || name == Rules {
		return nil, nil
	}
	chosen, ok := s.Providers[name]
	if !ok {
		return nil, fmt.Errorf("fournisseur actif %q non décrit", name)
	}
	if err := validate(chosen); err != nil {
		return nil, fmt.Errorf("fournisseur %q : %w", name, err)
	}
	provider := &Provider{Name: name, BaseURL: chosen.BaseURL, Model: chosen.Model,
		ReasoningEffort: chosen.ReasoningEffort}
	if chosen.APIKeyEnv != "" {
		if provider.APIKey = getenv(chosen.APIKeyEnv); provider.APIKey == "" {
			return nil, fmt.Errorf("variable d'environnement %s vide", chosen.APIKeyEnv)
		}
	}
	return provider, nil
}
