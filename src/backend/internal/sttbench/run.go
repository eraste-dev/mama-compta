package sttbench

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"mamancompta/internal/speech"
)

// Provider est un fournisseur à mesurer, derrière le même port que l'application (Strategy).
type Provider struct {
	Name        string
	Transcriber speech.Transcriber
}

// audioTypes : extensions d'enregistrement acceptées, dans l'ordre de recherche.
var audioTypes = []struct{ ext, mime string }{
	{".webm", "audio/webm"}, {".wav", "audio/wav"}, {".ogg", "audio/ogg"},
	{".m4a", "audio/mp4"}, {".mp3", "audio/mpeg"},
}

// findAudio retourne le chemin et le type de l'enregistrement d'une phrase, s'il existe.
func findAudio(dir string, clip Clip) (path, mime string, found bool) {
	for _, t := range audioTypes {
		candidate := filepath.Join(dir, clip.ID+t.ext)
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, t.mime, true
		}
	}
	return "", "", false
}

// Recorded garde les phrases dont l'enregistrement existe : on peut mesurer avant d'avoir tout dit.
func Recorded(clips []Clip, dir string) []Clip {
	var kept []Clip
	for _, clip := range clips {
		if _, _, found := findAudio(dir, clip); found {
			kept = append(kept, clip)
		}
	}
	return kept
}

// LoadAudio lit l'enregistrement d'une phrase.
//
// Erreurs : fichier absent ou illisible. Le message ne contient pas l'audio.
func LoadAudio(dir string, clip Clip) (speech.Audio, error) {
	path, mime, found := findAudio(dir, clip)
	if !found {
		return speech.Audio{}, fmt.Errorf("pas d'enregistrement pour %q", clip.ID)
	}
	data, err := os.ReadFile(path) // #nosec G304 -- dossier donné par l'opérateur, nom borné par le corpus
	if err != nil {
		return speech.Audio{}, fmt.Errorf("enregistrement illisible pour %q: %w", clip.ID, err)
	}
	return speech.Audio{Data: data, Type: mime}, nil
}

// Run transcrit les phrases une à une (jamais en parallèle : cela fausserait les délais).
// Un échec est noté dans le résultat et la mesure continue.
func Run(ctx context.Context, provider Provider, clips []Clip, dir string) []Result {
	results := make([]Result, 0, len(clips))
	for _, clip := range clips {
		result := Result{Clip: clip}
		audio, err := LoadAudio(dir, clip)
		if err == nil {
			start := time.Now()
			var transcript speech.Transcript
			transcript, err = provider.Transcriber.Transcribe(ctx, audio)
			result.Took = time.Since(start)
			result.Heard = transcript.Text
		}
		if err != nil {
			result.Err = err.Error()
		}
		results = append(results, result)
	}
	return results
}
