package speech

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func answering(t *testing.T, status int, body string, check func(*http.Request)) *OpenAICompatible {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if check != nil {
			check(r)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return NewOpenAICompatible(Settings{BaseURL: server.URL + "/v1", Model: "m", APIKey: "k"})
}

var sample = Audio{Data: []byte("son"), Type: "audio/webm"}

func TestTranscribeSendsTheAudioInFrench(t *testing.T) {
	subject := answering(t, http.StatusOK, `{"text":" Bonjour.\n"}`, func(r *http.Request) {
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(file)
		if r.URL.Path != "/v1/audio/transcriptions" || string(data) != "son" || header.Filename != "audio.webm" {
			t.Fatalf("requête inattendue : %s %s", r.URL.Path, header.Filename)
		}
		if r.FormValue("language") != "fr" || r.FormValue("model") != "m" ||
			r.Header.Get("Authorization") != "Bearer k" {
			t.Fatal("réglages absents")
		}
	})

	text, err := subject.Transcribe(context.Background(), sample)

	if err != nil || text != "Bonjour." {
		t.Fatalf("%q %v", text, err)
	}
}

func TestTranscribeReportsFailuresWithoutContent(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
	}{"statut": {http.StatusBadGateway, "secret"}, "illisible": {http.StatusOK, "secret"}} {
		t.Run(name, func(t *testing.T) {
			_, err := answering(t, c.status, c.body, nil).Transcribe(context.Background(), sample)

			if err == nil || strings.Contains(err.Error(), "secret") {
				t.Fatalf("erreur attendue et sans contenu : %v", err)
			}
		})
	}
}
