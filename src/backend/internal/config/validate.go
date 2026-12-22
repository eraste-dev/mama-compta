package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strings"
)

// openAICompatible est le seul adaptateur écrit à ce jour.
const openAICompatible = "openai_compatible"

// localHosts désigne la machine elle-même, y compris vue depuis un conteneur ;
// « stt » est le service de transcription de compose.yaml, sans accès à Internet.
var localHosts = []string{"localhost", "127.0.0.1", "::1", "host.docker.internal", "stt"}

// validate protège les données : tout envoi hors de la machine doit être déclaré
// (NFR-007) et chiffré (NFR-005).
func validate(e entry) error {
	if e.Type != openAICompatible {
		return fmt.Errorf("type %q non pris en charge", e.Type)
	}
	if e.Model == "" {
		return errors.New("model obligatoire")
	}
	return checkDestination(e)
}

// checkDestination contrôle où partent les phrases et la clé.
func checkDestination(e entry) error {
	address, err := url.Parse(e.BaseURL)
	if err != nil || address.Hostname() == "" || (address.Scheme != "http" && address.Scheme != "https") {
		return errors.New("base_url invalide")
	}
	local := slices.Contains(localHosts, address.Hostname())
	if (!local || isCloudModel(e.Model)) && !e.ExternalData {
		return errors.New("les phrases sortiraient de la machine : external_data: true requis")
	}
	if !local && address.Scheme != "https" {
		return errors.New("https obligatoire hors de la machine")
	}
	return nil
}

// isCloudModel reconnaît les modèles qu'Ollama exécute sur ses serveurs.
func isCloudModel(model string) bool {
	return strings.HasSuffix(model, ":cloud") || strings.HasSuffix(model, "-cloud")
}

// CheckProvider valide l'adaptateur et l'adresse d'un fournisseur saisi dans le back-office (FR-042).
// Mêmes règles que le fichier de configuration, plus celles d'une adresse modifiable : pas d'identifiant dans
// l'adresse, pas d'adresse IP privée ou de métadonnées de nuage qui ne soit pas prévue (NFR-005).
func CheckProvider(kind, baseURL string, externalData bool) error {
	if kind != openAICompatible {
		return fmt.Errorf("type %q non pris en charge", kind)
	}
	address, err := url.Parse(baseURL)
	if err != nil || address.User != nil || address.RawQuery != "" || address.Fragment != "" {
		return errors.New("base_url invalide")
	}
	if ip, perr := netip.ParseAddr(address.Hostname()); perr == nil && !slices.Contains(localHosts, address.Hostname()) &&
		(ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLoopback() || ip.IsUnspecified()) {
		return errors.New("adresse du réseau interne non prévue")
	}
	return checkDestination(entry{Type: kind, BaseURL: baseURL, Model: "x", ExternalData: externalData})
}

// CheckModel refuse un modèle exécuté sur des serveurs distants (Ollama « cloud ») pour un fournisseur
// qui n'a pas déclaré que les phrases sortent de la machine (NFR-007).
func CheckModel(model string, externalData bool) error {
	if model == "" {
		return errors.New("model obligatoire")
	}
	if isCloudModel(model) && !externalData {
		return errors.New("modèle distant : les phrases sortiraient de la machine")
	}
	return nil
}
