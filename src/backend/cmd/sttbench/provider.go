package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"mamancompta/internal/speech"
)

// parseProvider lit « nom=adresse,modèle[,VARIABLE_DE_CLÉ] ». La clé n'est jamais écrite en
// ligne de commande (elle resterait dans l'historique) : on donne le nom de la variable.
// external vaut vrai quand l'adresse n'est pas en http : les voix quittent alors la machine
// (NFR-007) et l'opérateur doit l'accepter explicitement.
//
// Erreurs : format incomplet, adresse invalide, variable de clé vide.
func parseProvider(spec string, getenv func(string) string) (string, speech.Settings, bool, error) {
	name, parts, err := splitSpec(spec)
	if err != nil {
		return "", speech.Settings{}, false, err
	}
	address, err := url.Parse(parts[0])
	if err != nil || (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" {
		return "", speech.Settings{}, false, fmt.Errorf("adresse invalide pour %q", name)
	}
	settings := speech.Settings{BaseURL: parts[0], Model: parts[1]}
	if len(parts) == 3 {
		if settings.APIKey = getenv(parts[2]); settings.APIKey == "" {
			return "", speech.Settings{}, false, fmt.Errorf("variable %s vide pour %q", parts[2], name)
		}
	}
	return name, settings, address.Scheme == "https", nil
}

// splitSpec sépare « nom=adresse,modèle[,clé] » en nom et morceaux.
func splitSpec(spec string) (string, []string, error) {
	name, rest, ok := strings.Cut(spec, "=")
	parts := strings.Split(rest, ",")
	if !ok || name == "" || len(parts) < 2 || len(parts) > 3 || parts[1] == "" {
		return "", nil, errors.New("format attendu : nom=adresse,modèle[,VARIABLE_CLÉ]")
	}
	return name, parts, nil
}
