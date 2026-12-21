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
	// journalQuery : « c'est quoi ma dernière opération ? », « qu'est-ce qui est déjà noté ? » : le code répond du journal.
	journalQuery = regexp.MustCompile(`derni[èe]res? (?:op[ée]ration|vente|achat|d[ée]pense|ligne)|` +
		`(?:déjà|deja) (?:enregistr|not)\p{L}*|(?:qu'est-ce que|ce que) j'ai (?:déjà )?(?:enregistré|noté)|` +
		`qu'est-ce (?:qui est|que vous avez) (?:déjà )?(?:enregistré|noté)`)
	owedQuery = regexp.MustCompile(`combien.*\bdoi(?:t|vent)\b|\bqui m(?:e|'en) doit|\bqui me doivent`)
	unit      = regexp.MustCompile(
		`\b(sacs?|bidons?|cartons?|kilos?|tas|paniers?|bouteilles?|paquets?|boîtes?) (de |d')`)
	personal   = regexp.MustCompile(`maison|enfant|école|personnel|\bpour moi\b|\bperso\b|famille`)
	product    = regexp.MustCompile(`(?:\bde |\bdu |\bdes |\bd')(\p{L}+)`)
	operations = []struct {
		words *regexp.Regexp
		kind  entries.Kind
	}{
		// Acheter ou prendre « pour vendre » est un achat : à lire avant les mots de vente.
		{regexp.MustCompile(`(?:acheté|achat|achète|\bpr[iî]s?\b).{0,40}pour (?:la |le |les |l')?(?:re)?vendre`), entries.Purchase},
		// Passé et présent : « j'ai vendu », « je vends ». \b écarte « vendredi ».
		{regexp.MustCompile(`vendu|vente|\bvends?\b|\bvendre\b|ma journée`), entries.Sale},
		// Un fournisseur dit par son nom, ou un réapprovisionnement, est un achat.
		{regexp.MustCompile(`acheté|achat|achète|approvisionn|(?:chez|auprès d|au|du) (?:le |la |l')?(?:grossiste|fournisseur)`),
			entries.Purchase},
		{regexp.MustCompile(`dépens|payé|\bpaie\b|\bpaye\b`), entries.BusinessExpense},
		// Un frais dit par son nom : « le transport m'a pris 700 ». Le nom évite de lire
		// « la cliente m'a pris trois sacs » comme une dépense.
		{regexp.MustCompile(`\b(?:transport|taxi|gbaka|loyer|sachets?|gardien|patente)\b|m'a coûté`),
			entries.BusinessExpense},
	}
)

// erasureQuestion : une question sur l'effacement (« peut-on effacer mes données ? ») n'est pas un ordre, elle ne lance rien.
// hesitation : « un instant », « euh », « attendez » ne demandent rien : on attend, sans faire répéter ni alerter une personne.
var hesitation = regexp.MustCompile(`^(?:euh+|heu+|hum+|un instant|une seconde|un moment|attendez|attends|patientez|une minute|deux secondes)[\s.!…,]*(?:s'il vous plaît|svp)?[\s.!]*$`)

// ambiguousPaid : « ma payé » peut être « m'a payé » (on m'a payé) ou « j'ai payé » : le sens change l'opération.
var ambiguousPaid = regexp.MustCompile(`\bma pay(?:é|e)(?:[^\p{L}]|$)`)

var erasureQuestion = regexp.MustCompile(`peut-on|puis-je|peux-je|est-ce que|\bcomment\b|possible|on peut|je peux`)

// outflowWords : de l'argent est sorti, sans dire pour quoi (« sortie de 200 000 », « j'ai sorti 5 000 »).
var outflowWords = regexp.MustCompile(`\bsorties?\b|\bsorti\b|décaissement`)

// personalAnswer : « pour moi », « perso », « pour la famille » répondent à « pour qui ? » en disant dépense personnelle.
var personalAnswer = regexp.MustCompile(`maison|enfant|école|personnel|\bmoi\b|perso|famille`)

// isOutflow dit si la phrase donne une sortie d'argent avec un montant mais sans nature : il faut la demander (FR-004).
func isOutflow(text string) bool {
	if operationKind(text) != 0 || !outflowWords.MatchString(text) {
		return false
	}
	_, err := money.Candidate(text)
	return err == nil
}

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
