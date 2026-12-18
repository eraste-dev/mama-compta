package compbench

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mamancompta/internal/money"
)

func writeCorpus(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "corpus.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadCorpusReadsPhrases(t *testing.T) {
	path := writeCorpus(t, `{"phrases":[
		{"id":"v01","group":"vente","text":"j'ai vendu du riz à 5000","expect":{"intent":"sale","amount":5000}},
		{"id":"p01","group":"piege","text":"bonjour","expect":{"intent":"none"}}]}`)

	corpus, err := LoadCorpus(path)

	if err != nil || len(corpus.Phrases) != 2 || corpus.Phrases[0].Expect.Amount != 5000 {
		t.Fatalf("corpus mal lu : %+v, %v", corpus, err)
	}
}

func TestLoadCorpusRejectsInvalidFiles(t *testing.T) {
	cases := map[string]string{
		"vide":                   `{"phrases":[]}`,
		"hors format":            `pas du json`,
		"id invalide":            `{"phrases":[{"id":"../x","group":"g","text":"a","expect":{"intent":"none"}}]}`,
		"id en double":           `{"phrases":[{"id":"a","group":"g","text":"x","expect":{"intent":"none"}},{"id":"a","group":"g","text":"y","expect":{"intent":"none"}}]}`,
		"texte absent":           `{"phrases":[{"id":"a","group":"g","text":"","expect":{"intent":"none"}}]}`,
		"intention connue":       `{"phrases":[{"id":"a","group":"g","text":"x","expect":{"intent":"inconnue"}}]}`,
		"montant négatif":        `{"phrases":[{"id":"a","group":"g","text":"x","expect":{"intent":"sale","amount":-5}}]}`,
		"opération sans montant": `{"phrases":[{"id":"a","group":"g","text":"x","expect":{"intent":"sale"}}]}`,
		"question avec montant":  `{"phrases":[{"id":"a","group":"g","text":"x","expect":{"intent":"owed","amount":5}}]}`,
		"jour inconnu":           `{"phrases":[{"id":"a","group":"g","text":"x","expect":{"intent":"none","day":"lundi dernier"}}]}`,
	}
	for name, content := range cases {
		if _, err := LoadCorpus(writeCorpus(t, content)); err == nil {
			t.Errorf("%s : accepté à tort", name)
		}
	}
}

// Le corpus livré doit être cohérent : dit correctement, chaque phrase redonne son montant.
// Sinon une erreur du corpus passerait pour une erreur de la compréhension.
func TestShippedCorpusIsConsistent(t *testing.T) {
	corpus, err := LoadCorpus("../../../eval/comprehension/corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(corpus.Phrases) < 55 {
		t.Errorf("%d phrases ; au moins 55 attendues", len(corpus.Phrases))
	}
	for _, p := range corpus.Phrases {
		if p.Expect.Amount == 0 || p.Group == "quantite" { // quantité × prix : le code multiplie, money.Parse lit un seul montant
			continue
		}
		got, err := money.Parse(strings.ToLower(p.Text))
		if err != nil || int64(got) != p.Expect.Amount {
			t.Errorf("%s : %q ne redonne pas %d (%d, %v)", p.ID, p.Text, p.Expect.Amount, got, err)
		}
	}
}
