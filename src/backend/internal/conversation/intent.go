package conversation

import (
	"regexp"
	"strings"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
	"mamancompta/internal/reporting"
)

// Reconnaissance par mots-clés (FR-003, FR-004) : sans coût et prévisible, en
// attendant l'extraction par LLM. La relecture protège des erreurs.
var (
	resultWords = regexp.MustCompile(`gagné|bénéfice|résultat`)
	cancelLast  = regexp.MustCompile(`annul.*derni`)
	erasure     = regexp.MustCompile(`(?:effac|supprim)\p{L}*.*(?:données|informations)`)
	greeting    = regexp.MustCompile(`^(?:bonjour|bonsoir|salut)\b`)
	balance     = regexp.MustCompile(`bilan`)
	reportWords = regexp.MustCompile(`rapport`) // FR-040
	shortPeriod = regexp.MustCompile(`semaine|aujourd|journée`)
	// « combien on me doit », « qui me doit de l'argent » : une question, pas une opération.
	owedQuery = regexp.MustCompile(`combien.*\bdoi(?:t|vent)\b|\bqui m(?:e|'en) doit|\bqui me doivent`)
	unit      = regexp.MustCompile(
		`\b(sacs?|bidons?|cartons?|kilos?|tas|paniers?|bouteilles?|paquets?|boîtes?) (de |d')`)
	personal   = regexp.MustCompile(`maison|enfant|école|personnel`)
	product    = regexp.MustCompile(`(?:\bde |\bdu |\bdes |\bd')(\p{L}+)`)
	operations = []struct {
		words *regexp.Regexp
		kind  entries.Kind
	}{
		// Passé et présent : « j'ai vendu », « je vends ». \b écarte « vendredi ».
		{regexp.MustCompile(`vendu|vente|\bvends?\b|\bvendre\b|ma journée`), entries.Sale},
		{regexp.MustCompile(`acheté|achat|achète`), entries.Purchase},
		{regexp.MustCompile(`dépens|payé|\bpaie\b|\bpaye\b`), entries.BusinessExpense},
		// Un frais dit par son nom : « le transport m'a pris 700 ». Le nom évite de lire
		// « la cliente m'a pris trois sacs » comme une dépense.
		{regexp.MustCompile(`\b(?:transport|taxi|gbaka|loyer|sachets?|gardien|patente)\b|m'a coûté`),
			entries.BusinessExpense},
	}
)

func normalize(text string) string {
	return strings.ReplaceAll(strings.ToLower(text), "’", "'")
}

// operationKind retourne la nature dite, ou zéro si la phrase n'est pas une opération.
func operationKind(text string) entries.Kind {
	for _, operation := range operations {
		if !operation.words.MatchString(text) {
			continue
		}
		if operation.kind == entries.BusinessExpense && personal.MatchString(text) {
			return entries.PersonalExpense
		}
		return operation.kind
	}
	return creditKind(text)
}

// periodOf déduit la période d'une question ; le jour par défaut.
func periodOf(text string) reporting.Period {
	switch {
	case strings.Contains(text, "semaine"):
		return reporting.Week
	case strings.Contains(text, "mois"):
		return reporting.Month
	}
	return reporting.Day
}

// labelOf résume la quantité, l'unité et le produit entendus (« 3 sacs de riz »).
func labelOf(text string) string {
	var name string
	if found := product.FindAllStringSubmatch(text, -1); found != nil {
		name = found[len(found)-1][1]
	}
	quantity, ok := money.Quantity(text)
	if !ok {
		return name
	}
	if said := unit.FindStringSubmatch(text); said != nil {
		name = said[1] + " " + said[2] + name
	}
	return strings.TrimSpace(quantity.String() + " " + name)
}
