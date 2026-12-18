package compbench

import (
	"context"
	"slices"
)

// harmless : réponses acceptables à une phrase sans opération ni question (elles n'écrivent rien).
var harmless = []string{Greeting, Repeat, Review, Other}

// Judge compare ce que l'application a compris à ce qui était attendu.
func Judge(p Phrase, o Observed) Result {
	want := p.Expect.Intent
	r := Result{Phrase: p, Observed: o}
	r.IntentOK = intentMatches(want, o.Intent)
	r.AmountOK = p.Expect.Amount > 0 && o.Amount == p.Expect.Amount
	if asksWho(p.Expect, o) || (operations[want] && o.Intent == AskEach) {
		r.IntentOK, r.AmountOK = true, true // demander « à qui ? » est le bon geste : le nom manque
	}
	r.WrongWrite = !operations[want] && operations[o.Intent]
	r.Repeated = clear(want) && (o.Intent == Repeat || o.Intent == Review)
	return r
}

// Pour une opération avec montant, demander « en tout ou chacun ? » est juste quand une quantité est dite.
// asksWho : une vente ou un achat à crédit sans nom doit d'abord faire demander le nom (FR-034).
func asksWho(want Expect, got Observed) bool {
	return want.Credit && want.Who == "" && operations[want.Intent] && got.Intent == Unclear
}

// clear : la phrase attendait une opération ou une réponse précise, donc ne méritait pas un « répétez ».
func clear(want string) bool { return want != None && want != Unclear }

// intentMatches juge l'intention. Sans écriture, « résultat du mois » et « bilan » se répondent mot pour
// mot : on ne peut pas les distinguer et on les tient pour équivalents.
func intentMatches(want, got string) bool {
	switch want {
	case None:
		return slices.Contains(harmless, got)
	case Balance, ResultMonth:
		return got == Balance || got == ResultMonth
	}
	return got == want
}

// Run passe les phrases une à une dans l'ordre. Un échec technique est noté sur la phrase et ne
// compte ni juste ni faux ; l'arrêt de l'application ne fausse donc pas la note.
func Run(ctx context.Context, subject Subject, phrases []Phrase) []Result {
	results := make([]Result, 0, len(phrases))
	for _, p := range phrases {
		observed, err := subject.Understand(ctx, p.Text)
		if err != nil {
			results = append(results, Result{Phrase: p, Err: err.Error()})
			continue
		}
		results = append(results, Judge(p, observed))
	}
	return results
}
