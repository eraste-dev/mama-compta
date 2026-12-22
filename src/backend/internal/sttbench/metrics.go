package sttbench

import (
	"regexp"
	"strings"

	"mamancompta/internal/money"
)

var (
	digitGroup  = regexp.MustCompile(`(\d) (\d{3})\b`)
	punctuation = regexp.MustCompile(`[^\p{L}\p{N}' ]+`)
)

// words découpe un texte en mots comparables : minuscules, sans ponctuation, « 75 000 » = « 75000 ».
func words(text string) []string {
	text = strings.ToLower(strings.ReplaceAll(text, "’", "'"))
	for digitGroup.MatchString(text) {
		text = digitGroup.ReplaceAllString(text, "$1$2")
	}
	return strings.Fields(punctuation.ReplaceAllString(text, " "))
}

// WordErrorRate est la part de mots faux (substitutions, oublis, ajouts) entre la phrase dite
// et la phrase entendue, bornée à 1. Sans phrase attendue, toute parole entendue vaut 1 :
// c'est une invention (Whisper sur un silence).
func WordErrorRate(reference, heard string) float64 {
	ref, got := words(reference), words(heard)
	if len(ref) == 0 {
		if len(got) == 0 {
			return 0
		}
		return 1
	}
	rate := float64(editDistance(ref, got)) / float64(len(ref))
	return min(rate, 1)
}

// editDistance est la distance de Levenshtein entre deux suites de mots.
func editDistance(a, b []string) int {
	previous := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}
	for i := 1; i <= len(a); i++ {
		current := make([]int, len(b)+1)
		current[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			current[j] = min(previous[j]+1, current[j-1]+1, previous[j-1]+cost)
		}
		previous = current
	}
	return previous[len(b)]
}

// AmountMatches dit si le montant lu par l'application dans la phrase entendue est le bon.
// C'est la mesure qui compte (NFR-003) : un mot faux sans effet sur le montant est sans gravité.
// Sans montant attendu, il n'y a rien à vérifier.
func AmountMatches(heard string, want int64) bool {
	if want == 0 {
		return true
	}
	got, err := money.Parse(heard)
	return err == nil && int64(got) == want
}
