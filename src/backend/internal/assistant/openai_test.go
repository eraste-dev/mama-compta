package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func server(t *testing.T, status int, content string, seen *map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, seen)
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]string{"content": content}}}})
	}))
}

func TestReplyReturnsTheModelAnswerAndSendsOnlyTheQuestion(t *testing.T) {
	var seen map[string]any
	srv := server(t, 200, " Bonjour, voici la réponse. ", &seen)
	defer srv.Close()
	a := NewOpenAICompatible(Settings{BaseURL: srv.URL, Model: "m", ReasoningEffort: "none"})
	got, err := a.Reply(context.Background(), Request{History: []Turn{{"merchant", "bonjour"}, {"assistant", "Bonjour"}}, Question: "C'est quoi la TVA ?", Help: []string{"Dites « mon rapport »."}})
	if err != nil || got != "Bonjour, voici la réponse." {
		t.Fatalf("%q %v", got, err)
	}
	messages := seen["messages"].([]any)
	last := messages[len(messages)-1].(map[string]any)
	if !strings.Contains(messages[0].(map[string]any)["content"].(string), "mon rapport") || len(messages) != 4 || messages[2].(map[string]any)["role"] != "assistant" || !strings.Contains(last["content"].(string), "TVA") || seen["reasoning_effort"] != "none" {
		t.Fatalf("requête : %v", seen)
	}
}

func TestReplyFailsOnAnErrorStatusOrAnEmptyAnswer(t *testing.T) {
	for name, srv := range map[string]*httptest.Server{"statut": server(t, 500, "x", nil), "vide": server(t, 200, "  ", nil)} {
		if _, err := NewOpenAICompatible(Settings{BaseURL: srv.URL}).Reply(context.Background(), Request{Question: "q"}); err == nil {
			t.Errorf("%s : une erreur est attendue", name)
		}
		srv.Close()
	}
}

func TestAnswerIsCutToAReadableLength(t *testing.T) {
	srv := server(t, 200, strings.Repeat("é", maxAnswer*2), nil)
	defer srv.Close()
	got, _ := NewOpenAICompatible(Settings{BaseURL: srv.URL}).Reply(context.Background(), Request{Question: "q"})
	if len([]rune(got)) != maxAnswer {
		t.Fatalf("longueur %d", len([]rune(got)))
	}
}

type stub struct {
	answer string
	err    error
}

func (s stub) Reply(context.Context, Request) (string, error) { return s.answer, s.err }

func TestFallbackUsesTheNextModelWhenTheFirstFails(t *testing.T) {
	got, err := Fallback(stub{err: errors.New("panne")}, stub{answer: "ok"}).Reply(context.Background(), Request{Question: "q"})
	if err != nil || got != "ok" {
		t.Fatalf("%q %v", got, err)
	}
	if Fallback() != nil {
		t.Fatal("une liste vide n'a pas d'assistant")
	}
}
