package speech

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
)

const (
	requestTimeout = 25 * time.Second // sous le délai d'écriture du serveur
	maxResponse    = 64 << 10
	language       = "fr" // seule langue du MVP
	// doubtfulLogProb : sous cette moyenne de log-probabilité (celle de Whisper, par segment),
	// la transcription est jugée douteuse. Valeur de départ, à calibrer sur de vraies voix
	// (NFR-003). Elle ne voit pas les phrases inventées avec assurance : le double « répétez »
	// de la conversation les rattrape.
	doubtfulLogProb = -1.0
)

// ErrFormat marque une réponse de transcription illisible ; le journal d'activité la distingue d'une panne (FR-044).
var ErrFormat = errors.New("transcription : réponse hors format")

// OpenAICompatible adapte (pattern Adapter) tout serveur exposant
// /audio/transcriptions : whisper.cpp, speaches, OpenAI, Groq…
type OpenAICompatible struct {
	settings Settings
	client   *http.Client
}

// NewOpenAICompatible prépare un client borné en durée, sans redirection pour que
// l'audio et la clé n'aillent que vers l'adresse configurée.
func NewOpenAICompatible(settings Settings) *OpenAICompatible {
	return &OpenAICompatible{settings: settings, client: &http.Client{
		Timeout: requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

// Transcribe implémente Transcriber (FR-002).
func (o *OpenAICompatible) Transcribe(ctx context.Context, audio Audio) (Transcript, error) {
	request, err := o.request(ctx, audio)
	if err != nil {
		return Transcript{}, err
	}
	response, err := o.client.Do(request)
	if err != nil {
		return Transcript{}, fmt.Errorf("transcription injoignable : %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return Transcript{}, fmt.Errorf("transcription : statut %d", response.StatusCode)
	}
	var answer struct {
		Text     string `json:"text"`
		Segments []struct {
			AvgLogProb float64 `json:"avg_logprob"`
		} `json:"segments"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, maxResponse)).Decode(&answer) != nil {
		return Transcript{}, ErrFormat
	}
	text := heardOrEmpty(strings.TrimSpace(answer.Text))
	scores := make([]float64, len(answer.Segments))
	for i, segment := range answer.Segments {
		scores[i] = segment.AvgLogProb
	}
	return Transcript{Text: text, Doubtful: text != "" && isDoubtful(scores)}, nil
}

// isDoubtful dit si la moyenne des scores des segments passe sous le seuil. Sans segment
// (fournisseur qui n'en donne pas), on ne doute pas : le double « répétez » reste actif.
func isDoubtful(scores []float64) bool {
	if len(scores) == 0 {
		return false
	}
	sum := 0.0
	for _, score := range scores {
		sum += score
	}
	return sum/float64(len(scores)) < doubtfulLogProb
}

// subtitleArtifacts sont des phrases que Whisper recopie de ses données de sous-titres
// quand il n'entend pas de parole.
var subtitleArtifacts = []string{"sous-titrage", "sous-titres", "merci d'avoir regardé", "abonnez-vous"}

// heardOrEmpty retourne "" quand le texte n'est pas une phrase dite : ni lettre ni chiffre
// (« ... » sur un silence), annotation entre * [ ou ( comme « *Musique* », ou artefact de
// sous-titres. Le serveur filtre déjà (--suppress-nst, VAD) ; ceci est une seconde barrière.
func heardOrEmpty(text string) string {
	if strings.IndexFunc(text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) < 0 {
		return ""
	}
	lower := strings.ToLower(strings.ReplaceAll(text, "’", "'"))
	if isAnnotation(lower) {
		return ""
	}
	for _, artifact := range subtitleArtifacts {
		if strings.Contains(lower, artifact) {
			return ""
		}
	}
	return text
}

// isAnnotation reconnaît un texte entièrement entouré de * [] ou ().
func isAnnotation(text string) bool {
	pairs := map[byte]byte{'*': '*', '[': ']', '(': ')'}
	closing, ok := pairs[text[0]]
	return ok && text[len(text)-1] == closing
}
