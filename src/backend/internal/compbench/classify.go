package compbench

import (
	"regexp"
	"strconv"
	"strings"
)

// proposalKinds fait correspondre le type d'une proposition de l'API à une intention du jeu.
var proposalKinds = map[string]string{
	"sale": Sale, "purchase": Purchase, "business_expense": BusinessExpense, "personal_expense": PersonalExpense,
}

// Les motifs suivent les phrases du catalogue de messages (internal/messages/locales/fr.json). Si une
// phrase y change, une réponse retombera sur « other » et le rapport le montrera tout de suite.
var (
	settled = regexp.MustCompile(`(?i)vous a payé|vous avez payé`)
	// noCredit : la phrase a été comprise comme un règlement, mais le journal neuf n'a aucun crédit à régler.
	noCredit = regexp.MustCompile(`aucun crédit noté`)
	balance  = regexp.MustCompile(`^Ce mois, d'après`)
	periods  = []struct {
		pattern *regexp.Regexp
		intent  string
	}{
		{regexp.MustCompile(`noté aujourd'hui`), ResultDay},
		{regexp.MustCompile(`noté cette semaine`), ResultWeek},
		{regexp.MustCompile(`noté ce mois`), ResultMonth},
	}
	askEach   = regexp.MustCompile(`en tout, ou .* chacun \?`)
	questions = regexp.MustCompile(`Quel est le montant|\bQui\b|À qui|Chez qui|mille ou|De quelle vente|seule vente ou|` +
		`marchandise, pour le commerce|Pour un total|déjà passé|Est-ce bien|aucun crédit`)
	owedWords = regexp.MustCompile(`Personne ne vous doit|à encaisser|à payer`)
	repeat    = regexp.MustCompile(`pouvez-vous répéter`)
	review    = regexp.MustCompile(`Une personne va vérifier`)
	greeting  = regexp.MustCompile(`^Bonjour\.`)
	francs    = regexp.MustCompile(`(\d[\d\s\x{00a0}\x{202f}]*)\s*francs`)
)

// Classify lit la réponse de l'application et dit ce qu'elle a compris.
//
// Pourquoi lire la réponse : c'est la seule chose qu'une commerçante perçoit, et le banc mesure ce qu'elle
// perçoit. expects et kind viennent du corps de la réponse de l'API (« yes_no », « sale »…).
func Classify(reply, expects, kind string, amount int64) Observed {
	observed := Observed{Intent: Other, Reply: reply}
	switch intent, ok := proposalKinds[kind]; {
	case expects == "scale":
		observed.Intent = Unclear
	case ok && !noCredit.MatchString(reply):
		observed.Intent, observed.Amount = intent, amount
	case noCredit.MatchString(reply), expects == "yes_no" && settled.MatchString(reply):
		observed.Intent, observed.Amount = Settlement, parseAmount(reply)
	default:
		observed.Intent = classifyText(reply)
	}
	return observed
}

// classifyText reconnaît une réponse qui n'est pas une proposition d'écriture.
func classifyText(reply string) string {
	if balance.MatchString(reply) {
		return Balance
	}
	for _, p := range periods {
		if p.pattern.MatchString(reply) {
			return p.intent
		}
	}
	switch {
	case askEach.MatchString(reply):
		return AskEach
	case questions.MatchString(reply):
		return Unclear
	case owedWords.MatchString(reply):
		return Owed
	case repeat.MatchString(reply):
		return Repeat
	case review.MatchString(reply):
		return Review
	case greeting.MatchString(reply):
		return Greeting
	}
	return Other
}

// parseAmount lit le premier montant en francs d'une réponse (« 5 000 francs »), 0 s'il n'y en a pas.
func parseAmount(reply string) int64 {
	match := francs.FindStringSubmatch(reply)
	if match == nil {
		return 0
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, match[1])
	value, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0
	}
	return value
}
