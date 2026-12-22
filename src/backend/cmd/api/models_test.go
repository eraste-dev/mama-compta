package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"mamancompta/internal/aiconfig"
)

func TestListModelsReadsTheOpenAIShapeAndSendsTheKeyAsBearer(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"data":[{"id":"a/b"},{"id":"c"}]}`))
	}))
	defer srv.Close()
	got, err := listModels(context.Background(), aiconfig.ProviderRef{BaseURL: srv.URL + "/v1/", APIKey: "clef-fictive"})
	if err != nil || !slices.Equal(got, []string{"a/b", "c"}) || auth != "Bearer clef-fictive" {
		t.Fatalf("%v %v %q", got, err, auth)
	}
}

func TestListModelsReadsTheGeminiShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"models":[{"name":"models/gemini-x"}]}`))
	}))
	defer srv.Close()
	if got, _ := listModels(context.Background(), aiconfig.ProviderRef{BaseURL: srv.URL}); !slices.Equal(got, []string{"gemini-x"}) {
		t.Fatalf("%v", got)
	}
}

func TestListModelsFailsWithoutLeakingTheKeyOnAnErrorOrARedirect(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"statut":     func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(401) },
		"redirection": func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "http://127.0.0.1:1/vol", http.StatusFound) },
		"format":     func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("pas du json")) },
	} {
		srv := httptest.NewServer(handler)
		_, err := listModels(context.Background(), aiconfig.ProviderRef{BaseURL: srv.URL, APIKey: "clef-fictive"})
		srv.Close()
		if err == nil || containsKey(err.Error()) {
			t.Errorf("%s : %v", name, err)
		}
	}
}

func containsKey(s string) bool { return len(s) >= 12 && (s == "clef-fictive" || indexOf(s, "clef-fictive") >= 0) }

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
