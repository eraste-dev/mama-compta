// Package sttbench compare des fournisseurs de transcription sur un même jeu de phrases
// fictives (NFR-003 : montants corrects, NFR-001 : délai). Outil de mesure, pas de production :
// il ne conserve aucun audio et ne journalise aucun texte.
package sttbench

import "time"

// Catégories de phrases du corpus. Une phrase sans texte attendu est un silence ou un bruit :
// toute transcription non vide y est une invention.
const (
	CategorySale    = "vente"
	CategorySilence = "silence"
)

// Clip est une phrase du corpus, avec ce que la personne devait dire.
type Clip struct {
	ID       string `json:"id"`       // nom du fichier audio, sans extension
	Category string `json:"category"` // vente, achat, depense, resultat, reponse, bruit, silence…
	Text     string `json:"text"`     // phrase dite ; vide pour un silence ou un bruit
	Amount   int64  `json:"amount"`   // montant en FCFA à retrouver ; 0 s'il n'y en a pas
}

// Corpus est le jeu de phrases.
type Corpus struct {
	Clips []Clip `json:"clips"`
}

// Result est la réponse d'un fournisseur pour une phrase.
type Result struct {
	Clip  Clip
	Heard string
	Took  time.Duration
	Err   string // vide si la transcription a abouti
}

// Summary résume un fournisseur sur tout le corpus.
type Summary struct {
	Provider     string
	Clips        int
	Failed       int
	AmountClips  int // phrases qui contiennent un montant
	AmountRight  int
	SilenceClips int // phrases où rien ne devait être entendu
	Invented     int // transcriptions non vides sur ces phrases
	MeanWER      float64
	P90          time.Duration
}
