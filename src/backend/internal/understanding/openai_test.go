package understanding

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func answering(t *testing.T, status int, body string, seen *http.Request, sent *string) *OpenAICompatible {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = *r
			raw, _ := io.ReadAll(r.Body)
			*sent = string(raw)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return NewOpenAICompatible(Settings{BaseURL: server.URL + "/v1", Model: "m", APIKey: "k"})
}

func TestInterpretSendsASchemaAndReadsTheAnswer(t *testing.T) {
	var seen http.Request
	var sent string
	body := `{"choices":[{"message":{"content":"{\"intent\":\"sale\",\"product\":\"riz\"}"}}]}`

	got, err := answering(t, http.StatusOK, body, &seen, &sent).Interpret(context.Background(), "phrase")

	if err != nil || got != (Interpretation{Intent: Sale, Product: "riz"}) {
		t.Fatalf("%v %v", got, err)
	}
	if seen.URL.Path != "/v1/chat/completions" || seen.Header.Get("Authorization") != "Bearer k" {
		t.Fatalf("requête inattendue : %s", seen.URL.Path)
	}
	for _, fragment := range []string{`"json_schema"`, `"phrase"`, `"temperature":0`} {
		if !strings.Contains(sent, fragment) {
			t.Fatalf("corps sans %s : %s", fragment, sent)
		}
	}
}

func TestInterpretReportsFailuresWithoutLeakingTheBody(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
	}{
		"statut":      {http.StatusInternalServerError, "secret"},
		"vide":        {http.StatusOK, `{"choices":[]}`},
		"hors format": {http.StatusOK, `{"choices":[{"message":{"content":"secret"}}]}`},
		"illisible":   {http.StatusOK, "secret"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := answering(t, c.status, c.body, nil, nil).Interpret(context.Background(), "phrase")

			if err == nil || strings.Contains(err.Error(), "secret") {
				t.Fatalf("erreur attendue et sans contenu : %v", err)
			}
		})
	}
}
