// Package config lit la configuration des fournisseurs d'IA (NFR-014), pour qu'aucun
// fournisseur ne soit écrit en dur. Voir docs/05-stack/fournisseurs-ia.md.
package config

// Config est la configuration validée.
type Config struct {
	Provider *Provider // compréhension ; nil : règles seules
	STT      *Provider // transcription ; nil : voix désactivée
}

// Provider est un fournisseur actif, clé résolue.
type Provider struct {
	Name            string
	BaseURL         string
	Model           string
	APIKey          string
	ReasoningEffort string
}

type file struct {
	LLM section `yaml:"llm"`
	STT section `yaml:"stt"`
}

// section décrit un rôle : ses fournisseurs possibles et celui qui est actif.
type section struct {
	Active    string           `yaml:"active"`
	Providers map[string]entry `yaml:"providers"`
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
