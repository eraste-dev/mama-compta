package sttbench

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"mamancompta/internal/speech"
)

type fakeTranscriber struct {
	text string
	err  error
}

func (f fakeTranscriber) Transcribe(context.Context, speech.Audio) (speech.Transcript, error) {
	return speech.Transcript{Text: f.text}, f.err
}

func audioDir(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestRecordedKeepsOnlyClipsWithAudio(t *testing.T) {
	dir := audioDir(t, "v1.webm", "v3.wav")
	clips := []Clip{{ID: "v1"}, {ID: "v2"}, {ID: "v3"}}

	got := Recorded(clips, dir)

	if len(got) != 2 || got[0].ID != "v1" || got[1].ID != "v3" {
		t.Fatalf("phrases enregistrées = %+v", got)
	}
}

func TestLoadAudioSetsMimeType(t *testing.T) {
	dir := audioDir(t, "v1.webm")

	audio, err := LoadAudio(dir, Clip{ID: "v1"})

	if err != nil || audio.Type != "audio/webm" || len(audio.Data) != 1 {
		t.Fatalf("audio = %+v, %v", audio, err)
	}
}

func TestLoadAudioFailsWithoutFile(t *testing.T) {
	if _, err := LoadAudio(t.TempDir(), Clip{ID: "v1"}); err == nil {
		t.Fatal("une erreur était attendue")
	}
}

func TestRunKeepsGoingAfterAFailure(t *testing.T) {
	dir := audioDir(t, "a.wav", "b.wav")
	clips := []Clip{{ID: "a", Text: "un"}, {ID: "b", Text: "deux"}}
	failing := Provider{Name: "panne", Transcriber: fakeTranscriber{err: errors.New("injoignable")}}

	results := Run(context.Background(), failing, clips, dir)

	if len(results) != 2 || results[0].Err == "" || results[1].Err == "" {
		t.Fatalf("chaque échec doit être noté sans arrêter la mesure : %+v", results)
	}
}

func TestRunRecordsHeardText(t *testing.T) {
	dir := audioDir(t, "a.wav")
	ok := Provider{Name: "ok", Transcriber: fakeTranscriber{text: "un"}}

	results := Run(context.Background(), ok, []Clip{{ID: "a", Text: "un"}}, dir)

	if results[0].Heard != "un" || results[0].Err != "" {
		t.Fatalf("résultat = %+v", results[0])
	}
}
