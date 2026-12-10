// Package config lit la configuration des fournisseurs d'IA (NFR-014), pour qu'aucun
// fournisseur ne soit écrit en dur. Voir docs/05-stack/fournisseurs-ia.md.
package config

// Config est la configuration validée.
type Config struct {
	Provider *Provider // nil : règles seules, aucune IA
}

// Provider est le fournisseur de compréhension actif, clé résolue.
type Provider struct {
	Name            string
	BaseURL         string
	Model           string
	APIKey          string
	ReasoningEffort string
}

type file struct {
	LLM struct {
		Active    string           `yaml:"active"`
		Providers map[string]entry `yaml:"providers"`
	} `yaml:"llm"`
}

// entry n'a volontairement aucun champ pour la clé : seul son nom de variable.
type entry struct {
	Type            string `yaml:"type"`
	BaseURL         string `yaml:"base_url"`
	Model           string `yaml:"model"`
	APIKeyEnv       string `yaml:"api_key_env"`
	ReasoningEffort string `yaml:"reasoning_effort"`
	ExternalData    bool   `yaml:"external_data"` // accord explicite : les phrases sortent
}
