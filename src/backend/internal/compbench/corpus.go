package compbench

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
)

var (
	validID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)
	// operations : intentions qui écrivent quelque chose et exigent un montant dans la phrase.
	operations = map[string]bool{
		Sale: true, Purchase: true, BusinessExpense: true, PersonalExpense: true, Settlement: true,
	}
	// withoutAmount : intentions qui ne portent aucun montant attendu.
	withoutAmount = map[string]bool{
		ResultDay: true, ResultWeek: true, ResultMonth: true, Balance: true, Owed: true, None: true,
	}
	validDays = map[string]bool{
		"": true, "today": true, "yesterday": true, "monday": true, "tuesday": true,
		"wednesday": true, "thursday": true, "friday": true, "saturday": true, "sunday": true,
	}
)

// LoadCorpus lit et valide le jeu de phrases.
//
// Erreurs : fichier illisible ou hors format, identifiant invalide ou en double, texte absent,
// intention inconnue, montant négatif, opération sans montant, question avec montant, jour inconnu,
// corpus vide.
func LoadCorpus(path string) (Corpus, error) {
	raw, err := os.ReadFile(path) // #nosec G304 -- chemin donné par l'opérateur en ligne de commande
	if err != nil {
		return Corpus{}, fmt.Errorf("corpus illisible : %w", err)
	}
	var corpus Corpus
	if err := json.Unmarshal(raw, &corpus); err != nil {
		return Corpus{}, fmt.Errorf("corpus hors format : %w", err)
	}
	if len(corpus.Phrases) == 0 {
		return Corpus{}, errors.New("corpus vide")
	}
	seen := map[string]bool{}
	for _, phrase := range corpus.Phrases {
		if err := check(phrase, seen); err != nil {
			return Corpus{}, err
		}
	}
	return corpus, nil
}

func check(p Phrase, seen map[string]bool) error {
	switch {
	case !validID.MatchString(p.ID):
		return fmt.Errorf("identifiant invalide : %q", p.ID)
	case seen[p.ID]:
		return fmt.Errorf("identifiant en double : %q", p.ID)
	case p.Text == "":
		return fmt.Errorf("texte absent pour %q", p.ID)
	}
	if err := checkExpect(p.ID, p.Expect); err != nil {
		return err
	}
	seen[p.ID] = true
	return nil
}

// checkExpect contrôle le résultat attendu : intention connue, montant cohérent avec elle, jour permis.
func checkExpect(id string, e Expect) error {
	switch {
	case e.Amount < 0:
		return fmt.Errorf("montant négatif pour %q", id)
	case !operations[e.Intent] && !withoutAmount[e.Intent] && e.Intent != Unclear:
		return fmt.Errorf("intention inconnue pour %q : %q", id, e.Intent)
	case operations[e.Intent] && e.Amount == 0:
		return fmt.Errorf("montant attendu pour %q", id)
	case withoutAmount[e.Intent] && e.Amount != 0:
		return fmt.Errorf("aucun montant attendu pour %q", id)
	case !validDays[e.Day]:
		return fmt.Errorf("jour inconnu pour %q : %q", id, e.Day)
	}
	return nil
}
