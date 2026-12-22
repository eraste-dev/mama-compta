package sttbench

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
)

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)

// LoadCorpus lit et valide le jeu de phrases. L'identifiant sert de nom de fichier audio :
// il est borné pour qu'il ne puisse jamais sortir du dossier d'audios.
//
// Erreurs : fichier illisible ou hors format, identifiant invalide ou en double, texte absent
// d'une phrase qui doit être dite, montant négatif, corpus vide.
func LoadCorpus(path string) (Corpus, error) {
	raw, err := os.ReadFile(path) // #nosec G304 -- chemin donné par l'opérateur en ligne de commande
	if err != nil {
		return Corpus{}, fmt.Errorf("corpus illisible : %w", err)
	}
	var corpus Corpus
	if err := json.Unmarshal(raw, &corpus); err != nil {
		return Corpus{}, fmt.Errorf("corpus hors format : %w", err)
	}
	if len(corpus.Clips) == 0 {
		return Corpus{}, errors.New("corpus vide")
	}
	seen := map[string]bool{}
	for _, clip := range corpus.Clips {
		if err := checkClip(clip, seen); err != nil {
			return Corpus{}, err
		}
	}
	return corpus, nil
}

func checkClip(clip Clip, seen map[string]bool) error {
	switch {
	case !validID.MatchString(clip.ID):
		return fmt.Errorf("identifiant invalide : %q", clip.ID)
	case seen[clip.ID]:
		return fmt.Errorf("identifiant en double : %q", clip.ID)
	case clip.Amount < 0:
		return fmt.Errorf("montant négatif pour %q", clip.ID)
	case clip.Text == "" && clip.Category != CategorySilence && clip.Category != "bruit":
		return fmt.Errorf("texte absent pour %q", clip.ID)
	}
	seen[clip.ID] = true
	return nil
}
