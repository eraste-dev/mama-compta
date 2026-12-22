// Package config lit la configuration des fournisseurs d'IA (NFR-014), pour qu'aucun
// fournisseur ne soit écrit en dur. Voir docs/05-stack/fournisseurs-ia.md.
package config

// Rôles de l'IA et valeur « sans IA ».
const (
	RoleLLM = "llm"
	RoleSTT = "stt"
	Rules   = "rules"
)

// Config est la configuration validée.
type Config struct {
	Provider *Provider // compréhension ; nil : règles seules
	STT      *Provider // transcription ; nil : voix désactivée
	// Catalog liste, par rôle et par nom, tous les fournisseurs décrits et valides : ce sont
	// les seuls que le back-office peut activer (FR-028).
	Catalog map[string][]Provider
	// Active donne le nom du fournisseur actif par rôle, ou Rules.
	Active map[string]string
}

// Provider est un fournisseur décrit dans le fichier, clé résolue si elle existe.
type Provider struct {
	Name            string
	BaseURL         string
	Model           string
	APIKey          string
	APIKeyEnv       string // nom de la variable d'environnement de la clé, jamais la clé
	ReasoningEffort string
	ExternalData    bool // les phrases quittent la machine
	KeyMissing      bool // variable d'environnement de la clé vide : ni test ni activation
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
