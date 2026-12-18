package knowledge

import (
	"context"
	"errors"
	"math"
	"slices"
	"sync"
)

const (
	// DefaultMinScore : en dessous, aucun texte n'est jugé proche. Réglé avec embeddinggemma sur 12 questions : le bon texte arrive à 0,48-0,63, le hors-sujet est le plus souvent sous 0,3.
	DefaultMinScore = 0.35
	// DefaultTop : au plus deux textes sont donnés à l'assistant, pour rester court.
	DefaultTop = 2
)

// Index range les articles par leurs vecteurs, calculés à la première recherche puis gardés en mémoire.
// Il est lié à un seul modèle de vecteurs : changer de modèle, c'est créer un nouvel Index.
//
// Pattern : Repository en mémoire (lecture seule).
type Index struct {
	embedder Embedder
	articles []Article
	minScore float64
	top      int

	mu      sync.Mutex
	vectors [][]float32
}

// NewIndex prépare un index sur les articles donnés. Sans modèle, nil : la base d'aide est désactivée.
func NewIndex(embedder Embedder, articles []Article) *Index {
	if embedder == nil {
		return nil
	}
	return &Index{embedder: embedder, articles: articles, minScore: DefaultMinScore, top: DefaultTop}
}

// Find retourne les textes les plus proches du sens de la question, du plus proche au moins proche.
// Rien de proche : liste vide, ce qui n'est pas une erreur. Erreur : le modèle de vecteurs est en panne.
func (x *Index) Find(ctx context.Context, question string) ([]string, error) {
	if err := x.ready(ctx); err != nil {
		return nil, err
	}
	asked, err := x.embedder.Embed(ctx, []string{question})
	if err != nil {
		return nil, err
	}
	return x.nearest(asked[0]), nil
}

// ready calcule les vecteurs des articles une seule fois (titre et texte ensemble).
func (x *Index) ready(ctx context.Context) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.vectors != nil {
		return nil
	}
	texts := make([]string, len(x.articles))
	for i, a := range x.articles {
		texts[i] = a.Title + ". " + a.Text
	}
	vectors, err := x.embedder.Embed(ctx, texts)
	if err != nil {
		return err
	}
	if len(vectors) != len(texts) {
		return errors.New("nombre de vecteurs inattendu")
	}
	x.vectors = vectors
	return nil
}

type scored struct {
	text  string
	score float64
}

func (x *Index) nearest(asked []float32) []string {
	var found []scored
	for i, v := range x.vectors {
		if s := cosine(asked, v); s >= x.minScore {
			found = append(found, scored{x.articles[i].Text, s})
		}
	}
	slices.SortFunc(found, func(a, b scored) int {
		switch {
		case a.score > b.score:
			return -1
		case a.score < b.score:
			return 1
		}
		return 0
	})
	if len(found) > x.top {
		found = found[:x.top]
	}
	out := make([]string, len(found))
	for i, f := range found {
		out[i] = f.text
	}
	return out
}

// cosine mesure la proximité de deux vecteurs (1 : même sens). Des tailles différentes ne se comparent pas.
func cosine(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
