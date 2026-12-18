package sttbench

import (
	"os"
	"path/filepath"
	"testing"
)

func writeCorpus(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "corpus.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadCorpusReadsClips(t *testing.T) {
	path := writeCorpus(t, `{"clips":[
		{"id":"v01","category":"vente","text":"j'ai vendu du riz à 5000","amount":5000},
		{"id":"s01","category":"silence","text":""}]}`)

	corpus, err := LoadCorpus(path)

	if err != nil || len(corpus.Clips) != 2 || corpus.Clips[0].Amount != 5000 {
		t.Fatalf("corpus mal lu : %+v, %v", corpus, err)
	}
}

func TestLoadCorpusRejectsInvalidFiles(t *testing.T) {
	cases := map[string]string{
		"identifiant en double": `{"clips":[{"id":"a","category":"x","text":"un"},{"id":"a","category":"x","text":"deux"}]}`,
		"identifiant vide":      `{"clips":[{"id":"","category":"x","text":"un"}]}`,
		"identifiant dangereux": `{"clips":[{"id":"../a","category":"x","text":"un"}]}`,
		"texte absent":          `{"clips":[{"id":"a","category":"vente","text":""}]}`,
		"montant négatif":       `{"clips":[{"id":"a","category":"x","text":"un","amount":-1}]}`,
		"fichier vide":          `{"clips":[]}`,
		"pas du JSON":           `ceci n'est pas du JSON`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadCorpus(writeCorpus(t, content)); err == nil {
				t.Fatal("une erreur était attendue")
			}
		})
	}
}

func TestLoadCorpusReportsMissingFile(t *testing.T) {
	if _, err := LoadCorpus(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Fatal("une erreur était attendue")
	}
}
