package knowledge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(t *testing.T, status int, data any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
}

func TestEmbedKeepsTheOrderOfTheTexts(t *testing.T) {
	srv := serve(t, 200, []map[string]any{{"index": 1, "embedding": []float32{0, 1}}, {"index": 0, "embedding": []float32{1, 0}}})
	defer srv.Close()
	got, err := NewOpenAICompatible(Settings{BaseURL: srv.URL, Model: "m"}).Embed(context.Background(), []string{"a", "b"})
	if err != nil || got[0][0] != 1 || got[1][1] != 1 {
		t.Fatalf("%v %v", got, err)
	}
}

func TestEmbedRefusesABadAnswer(t *testing.T) {
	bad := map[string]*httptest.Server{
		"statut":    serve(t, 500, nil),
		"nombre":    serve(t, 200, []map[string]any{{"index": 0, "embedding": []float32{1}}}),
		"vide":      serve(t, 200, []map[string]any{{"index": 0, "embedding": []float32{}}, {"index": 1, "embedding": []float32{1}}}),
		"doublon":   serve(t, 200, []map[string]any{{"index": 0, "embedding": []float32{1}}, {"index": 0, "embedding": []float32{1}}}),
		"hors rang": serve(t, 200, []map[string]any{{"index": 0, "embedding": []float32{1}}, {"index": 7, "embedding": []float32{1}}}),
	}
	for name, srv := range bad {
		if _, err := NewOpenAICompatible(Settings{BaseURL: srv.URL}).Embed(context.Background(), []string{"a", "b"}); err == nil {
			t.Errorf("%s : une erreur est attendue", name)
		}
		srv.Close()
	}
}

func TestEmbedRefusesNoTextAndTooManyTexts(t *testing.T) {
	o := NewOpenAICompatible(Settings{BaseURL: "http://127.0.0.1:1"})
	if _, err := o.Embed(context.Background(), nil); err == nil {
		t.Error("aucun texte : une erreur est attendue")
	}
	if _, err := o.Embed(context.Background(), make([]string, maxTexts+1)); err == nil {
		t.Error("trop de textes : une erreur est attendue")
	}
}
