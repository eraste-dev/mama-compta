package money

import (
	"regexp"
	"strings"
)

var (
	spaces  = strings.NewReplacer(" ", " ", " ", " ", "’", "'")
	grouped = regexp.MustCompile(`\b\d{1,3}(?:[ .]\d{3})+\b`)
	decimal = regexp.MustCompile(`\d[,.]\d`)
	// glued sépare le chiffre de son unité écrite collée : « 75000fcfa », « 200mille » (très courant sur téléphone).
	glued      = regexp.MustCompile(`(\d)(fcfa|cfa|francs?|f|milles?)\b`)
	digitsWord = regexp.MustCompile(`\d[\p{L}]`)
	separators = regexp.MustCompile(`[^\p{L}\p{N}']+`)
)

// tokenize découpe la phrase en mots et nombres comparables.
// Erreur ErrUnsupported pour les décimales et les abréviations (« 2,5 », « 75k »).
func tokenize(text string) ([]string, error) {
	clean := spaces.Replace(strings.ToLower(text))
	clean = grouped.ReplaceAllStringFunc(clean, func(group string) string {
		return strings.NewReplacer(" ", "", ".", "").Replace(group)
	})
	clean = glued.ReplaceAllString(clean, "$1 $2")
	if decimal.MatchString(clean) || digitsWord.MatchString(clean) {
		return nil, ErrUnsupported
	}
	return strings.Fields(separators.ReplaceAllString(clean, " ")), nil
}
