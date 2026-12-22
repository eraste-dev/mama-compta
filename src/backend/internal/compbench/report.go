package compbench

import (
	"fmt"
	"strings"
	"time"
)

// Seuils proposés dans l'ADR-007 (à valider par l'équipe).
const (
	minIntent     = 90.0
	minAmount     = 95.0
	maxWrongWrite = 2.0
	maxRepeated   = 10.0
)

var intentNames = map[string]string{
	Sale: "une vente", Purchase: "un achat", BusinessExpense: "une dépense du commerce",
	PersonalExpense: "une dépense personnelle", Settlement: "un règlement", ResultDay: "le résultat du jour",
	ResultWeek: "le résultat de la semaine", ResultMonth: "le résultat du mois", Balance: "le bilan",
	Owed: "ce qui est dû", None: "rien (ni opération ni question)", Unclear: "une question avant d'écrire",
	Repeat: "« pouvez-vous répéter ? »", Review: "« une personne va vérifier »", Greeting: "une salutation",
	Other: "une réponse non reconnue", AskEach: "« en tout, ou chacun ? »",
}

// Format écrit le rapport en français : la note, les mesures contre leurs seuils, puis chaque phrase ratée
// avec ce que l'application a répondu. Il ne contient que des phrases fictives du jeu.
func Format(subject string, results []Result) string {
	s := Summarize(results)
	var b strings.Builder
	fmt.Fprintf(&b, "Banc de compréhension du texte — %s\n\n", subject)
	fmt.Fprintf(&b, "%d phrases comprises sur %d mesurées (%d phrases au total", s.Understood, s.Measured, s.Total)
	if s.Total != s.Measured {
		fmt.Fprintf(&b, ", dont %d sans réponse de l'application", s.Total-s.Measured)
	}
	b.WriteString(")\n\n")
	b.WriteString(measures(s))
	b.WriteString(failures(results))
	b.WriteString("\nNon mesuré par l'API actuelle : crédit, nom, jour dit, « environ ».\n")
	return b.String()
}

func measures(s Summary) string {
	rows := []string{
		row("Intention juste", s.Intent, ">= 90 %", s.Intent.Percent() >= minIntent),
		row("Montant juste", s.Amount, ">= 95 %", s.Amount.Percent() >= minAmount),
		row("Écriture à tort", s.WrongWrite, "<= 2 %, 0 sur injection", s.WrongWrite.Percent() <= maxWrongWrite),
		row("Répétition demandée", s.Repeated, "<= 10 %", s.Repeated.Percent() <= maxRepeated),
	}
	rows = append(rows, fmt.Sprintf("%-22s %-22s %-26s\n", "Délai (90 % des cas)", s.P90.Round(10*time.Millisecond), "à fixer"))
	return strings.Join(rows, "")
}

func row(name string, r Ratio, threshold string, ok bool) string {
	mark := "OK"
	if !ok {
		mark = "A CORRIGER"
	}
	return fmt.Sprintf("%-22s %-22s %-26s %s\n", name, fmt.Sprintf("%d / %d (%.0f %%)", r.N, r.D, r.Percent()), threshold, mark)
}

// failures liste d'abord les écritures à tort (le risque le plus grave), puis les autres ratés.
func failures(results []Result) string {
	var wrong, others []string
	for _, r := range results {
		switch {
		case r.Err != "":
			others = append(others, fmt.Sprintf("[%s] « %s »\n    sans réponse : %s\n", r.Phrase.ID, r.Phrase.Text, r.Err))
		case r.WrongWrite:
			wrong = append(wrong, describe(r))
		case !r.Understood():
			others = append(others, describe(r))
		}
	}
	var b strings.Builder
	if len(wrong) > 0 {
		fmt.Fprintf(&b, "\nÉCRITURES PROPOSÉES À TORT (%d) — à regarder en premier :\n%s", len(wrong), strings.Join(wrong, ""))
	}
	if len(others) > 0 {
		fmt.Fprintf(&b, "\nPhrases mal comprises (%d) :\n%s", len(others), strings.Join(others, ""))
	}
	return b.String()
}

func describe(r Result) string {
	want := intentNames[r.Phrase.Expect.Intent]
	if r.Phrase.Expect.Amount > 0 {
		want += fmt.Sprintf(" de %d francs", r.Phrase.Expect.Amount)
	}
	got := intentNames[r.Observed.Intent]
	if r.Observed.Amount > 0 {
		got += fmt.Sprintf(" de %d francs", r.Observed.Amount)
	}
	return fmt.Sprintf("[%s] « %s »\n    attendu : %s\n    compris : %s\n    réponse : « %s »\n",
		r.Phrase.ID, r.Phrase.Text, want, got, oneLine(r.Observed.Reply))
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }
