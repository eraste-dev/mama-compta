package conversation

import (
	"regexp"
	"strings"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

// Le crédit se lit dans la phrase (FR-034). Rien de ce qui change le sens d'une opération
// ne doit être ignoré : la relecture le dit, la commerçante peut donc refuser.
//
// Attention au mot « crédit » seul : « du crédit de téléphone » est une marchandise vendue
// comptant. Seules les formes qui disent un paiement différé comptent.
var (
	// Go ne connaît pas les lettres accentuées dans \b : « à » et « é » en bordure de mot
	// demandent ces bornes explicites.
	creditWords = regexp.MustCompile(
		`(?:^|[^\p{L}])(?:à|a|en) crédit\b|\bfait crédit\b|\bme paiera\b|` +
			`\bpaiera (?:demain|plus tard)\b|\bpaie plus tard\b|\bdette\b|\bme doit\b`)
	// Sans verbe de vente ou d'achat, ces verbes disent le sens d'un crédit : « j'ai pris … à crédit »
	// est un achat, « j'ai donné … c'est une dette » une vente.
	takenWords = regexp.MustCompile(`\bpris\b`)
	givenWords = regexp.MustCompile(`(?:^|[^\p{L}])(?:donné|laissé|remis)(?:[^\p{L}]|$)`)
	// « il me doit 3 000 » dit une vente dont l'argent n'est pas encore rentré.
	owedToMe = regexp.MustCompile(`\bme doit\b`)
	// Le nom est lu dans la phrase d'origine pour garder la majuscule de la commerçante.
	whoAfterCredit = regexp.MustCompile(
		`(?i)crédit\s+(?:à|chez|pour)\s+((?:(?:mon|ma|mes|le|la|un|une)\s+)?\p{L}+)`)
	whoAfterSold = regexp.MustCompile(`(?i)\bvendu\s+à\s+(\p{L}+)`)
	possessive   = regexp.MustCompile(`(?i)^(mon|ma|mes)\s`)
	notAName     = map[string]bool{"crédit": true, "hier": true, "demain": true, "aujourd": true}
)

// creditOf dit si la phrase parle d'un crédit et, si elle le dit, pour qui (FR-034).
func creditOf(original string) (pending bool, who string) {
	if !creditWords.MatchString(normalize(original)) {
		return false, ""
	}
	return true, whoOf(original)
}

// whoOf lit le client ou le fournisseur. Vide s'il n'est pas dit : le nom reste facultatif.
func whoOf(original string) string {
	for _, pattern := range []*regexp.Regexp{whoAfterCredit, whoAfterSold} {
		found := pattern.FindStringSubmatch(original)
		if found == nil {
			continue
		}
		if name := strings.TrimSpace(found[1]); !notAName[strings.ToLower(name)] && !isNumber(name) {
			return addressed(name)
		}
	}
	return ""
}

// isNumber dit si le mot est un nombre dit en lettres : « pour vingt mille » est un montant.
func isNumber(word string) bool {
	// Candidate lit aussi un nombre ambigu (« vingt » seul), qui n'en reste pas moins un nombre.
	_, err := money.Candidate(strings.ToLower(word))
	return err == nil
}

// addressed passe « mon fournisseur » à « votre fournisseur » : le système s'adresse à elle.
func addressed(name string) string {
	loc := possessive.FindStringSubmatchIndex(name)
	if loc == nil {
		return name
	}
	owner := "votre"
	if strings.EqualFold(name[loc[2]:loc[3]], "mes") {
		owner = "vos"
	}
	return owner + name[loc[3]:]
}

// creditKind retrouve la nature d'un crédit dont le verbe n'est pas un verbe de vente ou d'achat.
// Zéro : la phrase n'a pas de sens connu.
func creditKind(text string) entries.Kind {
	if !creditWords.MatchString(text) {
		return 0
	}
	switch {
	case takenWords.MatchString(text):
		return entries.Purchase
	case givenWords.MatchString(text), owedToMe.MatchString(text):
		return entries.Sale
	}
	return 0
}
