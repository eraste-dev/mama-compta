package config

import (
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
)

// rules désigne le fonctionnement sans IA.
const rules = "rules"

// Load lit le fichier désigné ; chemin vide : règles seules. getenv fournit les
// secrets. Erreur : fichier illisible ou réglage refusé, à traiter comme fatale.
func Load(path string, getenv func(string) string) (Config, error) {
	if path == "" {
		return Config{}, nil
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
	name := f.LLM.Active
	if name == "" || name == rules {
		return Config{}, nil
	}
	chosen, ok := f.LLM.Providers[name]
	if !ok {
		return Config{}, fmt.Errorf("fournisseur actif %q non décrit", name)
	}
	if err := validate(chosen); err != nil {
		return Config{}, fmt.Errorf("fournisseur %q : %w", name, err)
	}
	provider := &Provider{Name: name, BaseURL: chosen.BaseURL, Model: chosen.Model,
		ReasoningEffort: chosen.ReasoningEffort}
	if chosen.APIKeyEnv != "" {
		if provider.APIKey = getenv(chosen.APIKeyEnv); provider.APIKey == "" {
			return Config{}, fmt.Errorf("variable d'environnement %s vide", chosen.APIKeyEnv)
		}
	}
	return Config{Provider: provider}, nil
}
