package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mamancompta/internal/speech"
)

type fakeTranscriber struct {
	text     string
	doubtful bool
	err      error
}

func (f fakeTranscriber) Transcribe(context.Context, speech.Audio) (speech.Transcript, error) {
	return speech.Transcript{Text: f.text, Doubtful: f.doubtful}, f.err
}

func upload(transcriber speech.Transcriber, contentType, body string) *httptest.ResponseRecorder {
	router := NewRouter(Config{Transcriber: transcriber})
	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/transcriptions",
		strings.NewReader(body))
	request.Header.Set("Content-Type", contentType)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestTranscriptionReturnsTheText(t *testing.T) {
	response := upload(fakeTranscriber{text: "bonjour"}, "audio/webm;codecs=opus", "son")

	if response.Code != http.StatusOK || response.Body.String() != `{"text":"bonjour","doubtful":false}` {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
}

func TestTranscriptionRefusals(t *testing.T) {
	cases := map[string]struct {
		transcriber speech.Transcriber
		contentType string
		body        string
		status      int
	}{
		"sans transcripteur": {nil, "audio/webm", "son", http.StatusServiceUnavailable},
		"formulaire":         {fakeTranscriber{}, "multipart/form-data", "son", http.StatusUnsupportedMediaType},
		"vide":               {fakeTranscriber{}, "audio/webm", "", http.StatusBadRequest},
		"trop gros": {fakeTranscriber{}, "audio/webm", strings.Repeat("a", maxAudioBytes+1),
			http.StatusRequestEntityTooLarge},
		"panne": {fakeTranscriber{err: errors.New("x")}, "audio/webm", "son", http.StatusBadGateway},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := upload(c.transcriber, c.contentType, c.body); got.Code != c.status {
				t.Fatalf("%d, attendu %d", got.Code, c.status)
			}
		})
	}
}

// FR-028 : « sans IA » choisi au back-office, la voix répond comme si elle n'était pas configurée.
func TestDisabledTranscriptionAnswers503(t *testing.T) {
	response := upload(fakeTranscriber{err: speech.ErrDisabled}, "audio/webm", "son")

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("code : %d", response.Code)
	}
}

// FR-016 : le doute de la transcription est transmis tel quel ; c'est la conversation qui décide.
func TestTranscriptionPassesTheDoubtOn(t *testing.T) {
	response := upload(fakeTranscriber{text: "bonjour", doubtful: true}, "audio/webm", "son")

	if response.Body.String() != `{"text":"bonjour","doubtful":true}` {
		t.Fatalf("%s", response.Body)
	}
}
