// Package understanding classe une phrase que les règles n'ont pas comprise (FR-003).
// Le modèle ne fournit jamais de montant : le code le lit dans la phrase d'origine.
package understanding

import "context"

// Intent est la demande reconnue.
type Intent string

// Intentions permises. L'effacement, l'annulation et la confirmation en sont exclus
// exprès : un modèle ne doit pas pouvoir les déclencher.
const (
	Sale            Intent = "sale"
	Purchase        Intent = "purchase"
	BusinessExpense Intent = "business_expense"
	PersonalExpense Intent = "personal_expense"
	ResultDay       Intent = "result_day"
	ResultWeek      Intent = "result_week"
	ResultMonth     Intent = "result_month"
	Balance         Intent = "balance"
	Owed            Intent = "owed"
	Other           Intent = "other"
)

// Interpretation est la réponse du modèle, à considérer comme non fiable.
type Interpretation struct {
	Intent  Intent `json:"intent"`
	Product string `json:"product"`
}

// Interpreter est le port (pattern Strategy) que chaque fournisseur implémente.
type Interpreter interface {
	// Interpret classe la phrase. Erreur si le fournisseur est indisponible ou
	// répond hors format ; elle ne contient ni la phrase ni la réponse.
	Interpret(ctx context.Context, text string) (Interpretation, error)
}

// Settings décrit la connexion à un fournisseur.
type Settings struct {
	BaseURL         string
	Model           string
	APIKey          string // vide pour un serveur local
	ReasoningEffort string // vide : non envoyé ; "none" évite la réflexion des modèles locaux
}
