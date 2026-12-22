package knowledge

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// bagEmbedder est un faux modèle : un vecteur par mot connu. Il évite tout appel réel.
type bagEmbedder struct {
	words []string
	err   error
	calls int
}

func (b *bagEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	b.calls++
	if b.err != nil {
		return nil, b.err
	}
	out := make([][]float32, len(texts))
	for i, t := range texts {
		out[i] = make([]float32, len(b.words))
		for j, w := range b.words {
			if strings.Contains(strings.ToLower(t), w) {
				out[i][j] = 1
			}
		}
	}
	return out, nil
}

var articles = []Article{{ID: "a", Title: "Rapport", Text: "Dites mon rapport du mois."}, {ID: "b", Title: "Crédit", Text: "Notez un crédit client."}}

func newIndex(e Embedder) *Index { return NewIndex(e, articles) }

func TestFindReturnsTheClosestTextFirst(t *testing.T) {
	x := newIndex(&bagEmbedder{words: []string{"rapport", "crédit"}})
	got, err := x.Find(context.Background(), "où voir mon rapport ?")
	if err != nil || len(got) != 1 || got[0] != "Dites mon rapport du mois." {
		t.Fatalf("%v %v", got, err)
	}
}

func TestFindReturnsNothingWhenNothingIsClose(t *testing.T) {
	x := newIndex(&bagEmbedder{words: []string{"rapport", "crédit", "météo"}})
	if got, err := x.Find(context.Background(), "quelle météo demain ?"); err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
}

func TestArticlesAreEmbeddedOnlyOnce(t *testing.T) {
	e := &bagEmbedder{words: []string{"rapport"}}
	x := newIndex(e)
	_, _ = x.Find(context.Background(), "rapport")
	_, _ = x.Find(context.Background(), "rapport")
	if e.calls != 3 { // une fois les articles, puis chaque question
		t.Fatalf("appels : %d", e.calls)
	}
}

func TestFindFailsWhenTheModelIsDownAndRetriesLater(t *testing.T) {
	e := &bagEmbedder{words: []string{"rapport"}, err: errors.New("panne")}
	x := newIndex(e)
	if _, err := x.Find(context.Background(), "rapport"); err == nil {
		t.Fatal("une erreur est attendue")
	}
	e.err = nil
	if got, err := x.Find(context.Background(), "rapport"); err != nil || len(got) == 0 {
		t.Fatalf("%v %v", got, err)
	}
}

func TestNoModelMeansNoIndex(t *testing.T) {
	if NewIndex(nil, articles) != nil || Fallback() != nil {
		t.Fatal("sans modèle, pas d'index")
	}
}

func TestCosineIgnoresDifferentSizes(t *testing.T) {
	if cosine([]float32{1}, []float32{1, 2}) != 0 || cosine([]float32{0}, []float32{0}) != 0 {
		t.Fatal("tailles différentes ou vecteur nul : 0")
	}
}

func TestEmbeddedArticlesAreComplete(t *testing.T) {
	list := Articles()
	if len(list) < 10 {
		t.Fatalf("articles : %d", len(list))
	}
	for _, a := range list {
		if a.ID == "" || a.Title == "" || len(a.Text) < 40 {
			t.Errorf("article incomplet : %+v", a)
		}
	}
}
