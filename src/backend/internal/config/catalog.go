package config

import (
	"cmp"
	"slices"
)

// catalogOf décrit tous les fournisseurs valides d'un rôle, triés par nom. Un fournisseur
// invalide ou sans clé n'arrête pas le démarrage : il est écarté ou signalé « clé
// manquante », seul le fournisseur actif doit être parfait (voir resolve).
func catalogOf(s section, getenv func(string) string) []Provider {
	var out []Provider
	for name, e := range s.Providers {
		if validate(e) != nil {
			continue
		}
		p := Provider{Name: name, BaseURL: e.BaseURL, Model: e.Model,
			ReasoningEffort: e.ReasoningEffort, ExternalData: e.ExternalData}
		p.APIKeyEnv = e.APIKeyEnv
		if e.APIKeyEnv != "" {
			p.APIKey = getenv(e.APIKeyEnv)
			p.KeyMissing = p.APIKey == ""
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Provider) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// activeName retourne le nom du fournisseur actif, ou Rules.
func activeName(s section) string {
	if s.Active == "" {
		return Rules
	}
	return s.Active
}
