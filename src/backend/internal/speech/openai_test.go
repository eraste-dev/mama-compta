package speech

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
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

	got, err := subject.Transcribe(context.Background(), sample)

	if text := got.Text; err != nil || text != "Bonjour." {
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

// Sur un silence, Whisper rend « ... » ou rien : ce n'est pas une phrase dite (FR-016).
func TestTranscribeTreatsPunctuationOnlyAsNothingHeard(t *testing.T) {
	for _, said := range []string{" ...\n", "…", " . ", "-", ""} {
		subject := answering(t, http.StatusOK, `{"text":`+strconvQuote(said)+`}`, nil)

		got, err := subject.Transcribe(context.Background(), sample)

		if text := got.Text; err != nil || text != "" {
			t.Fatalf("%q → %q %v", said, text, err)
		}
	}
}

func TestTranscribeKeepsShortRealAnswers(t *testing.T) {
	for _, said := range []string{"Oui.", "Non", "50"} {
		subject := answering(t, http.StatusOK, `{"text":`+strconvQuote(said)+`}`, nil)

		if got, _ := subject.Transcribe(context.Background(), sample); got.Text != said {
			t.Fatalf("%q → %q", said, got.Text)
		}
	}
}

func strconvQuote(s string) string { return strconv.Quote(s) }

// Whisper invente parfois des annotations de sous-titres sur du bruit : ce n'est pas une phrase dite.
func TestTranscribeDropsSubtitleArtifacts(t *testing.T) {
	for _, said := range []string{
		" *Musique de fin*", "[Musique]", "(applaudissements)",
		"Sous-titrage Société Radio-Canada", "Merci d'avoir regardé cette vidéo !", "Abonnez-vous à la chaîne",
	} {
		subject := answering(t, http.StatusOK, `{"text":`+strconvQuote(said)+`}`, nil)

		if got, err := subject.Transcribe(context.Background(), sample); err != nil || got.Text != "" {
			t.Fatalf("%q → %q %v", said, got.Text, err)
		}
	}
}

func TestTranscribeKeepsSentencesWithParenthesesInTheMiddle(t *testing.T) {
	said := "J'ai vendu du riz (cinq sacs) pour 5000 francs"
	subject := answering(t, http.StatusOK, `{"text":`+strconvQuote(said)+`}`, nil)

	if got, _ := subject.Transcribe(context.Background(), sample); got.Text != said {
		t.Fatalf("%q", got.Text)
	}
}

// FR-016 : la confiance se lit dans les segments ; la demande les réclame (verbose_json).
func TestTranscribeAsksForSegments(t *testing.T) {
	subject := answering(t, http.StatusOK, `{"text":"Bonjour."}`, func(r *http.Request) {
		if r.FormValue("response_format") != "verbose_json" {
			t.Fatalf("format : %q", r.FormValue("response_format"))
		}
	})

	_, _ = subject.Transcribe(context.Background(), sample)
}

func TestTranscribeFlagsLowConfidence(t *testing.T) {
	cases := map[string]struct {
		body     string
		doubtful bool
	}{
		"confiant":         {`{"text":"Oui.","segments":[{"avg_logprob":-0.2},{"avg_logprob":-0.4}]}`, false},
		"douteux":          {`{"text":"Oui.","segments":[{"avg_logprob":-1.4},{"avg_logprob":-1.2}]}`, true},
		"moyenne":          {`{"text":"Oui.","segments":[{"avg_logprob":-0.1},{"avg_logprob":-1.7}]}`, false},
		"sans segments":    {`{"text":"Oui."}`, false},
		"rien entendu":     {`{"text":"...","segments":[{"avg_logprob":-3}]}`, false},
		"limite exacte":    {`{"text":"Oui.","segments":[{"avg_logprob":-1.0}]}`, false},
		"juste en dessous": {`{"text":"Oui.","segments":[{"avg_logprob":-1.01}]}`, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := answering(t, http.StatusOK, c.body, nil).Transcribe(context.Background(), sample)

			if err != nil || got.Doubtful != c.doubtful {
				t.Fatalf("%+v %v", got, err)
			}
		})
	}
}
