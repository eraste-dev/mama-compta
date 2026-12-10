package messages

import (
	"regexp"
	"slices"
	"testing"
)

var placeholder = regexp.MustCompile(`\{\w+\}`)

func placeholdersOf(text string) []string {
	found := placeholder.FindAllString(text, -1)
	slices.Sort(found)
	return slices.Compact(found)
}

// Chaque langue doit avoir les mêmes clés et les mêmes {variables} que le français :
// une traduction ne peut ni oublier une phrase ni perdre un montant.
func TestEveryLocaleMatchesFrench(t *testing.T) {
	reference := load("fr")
	files, err := locales.ReadDir("locales")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		lang := file.Name()[:len(file.Name())-len(".json")]
		other := load(lang)
		if len(other) != len(reference) {
			t.Errorf("%s : %d phrases au lieu de %d", lang, len(other), len(reference))
		}
		for key, text := range reference {
			if !slices.Equal(placeholdersOf(other[key]), placeholdersOf(text)) || other[key] == "" {
				t.Errorf("%s : phrase %q absente ou variables différentes", lang, key)
			}
		}
	}
}

// Une clé mal écrite doit arrêter le programme au démarrage, pas dire du vide.
func TestUnknownKeyPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("clé inconnue acceptée")
		}
	}()
	fr.text("inconnue")
}
