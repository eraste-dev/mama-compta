// Package understanding fait lire une phrase par un modèle, qui remplit une fiche (FR-003).
// Le modèle ne calcule jamais et ne donne jamais de montant : il recopie le morceau de phrase qui le dit,
// et le code relit ce morceau, le contrôle dans la phrase d'origine et fait les calculs.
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
	SettlementIn    Intent = "settlement_in"  // un client rend de l'argent qu'il devait
	SettlementOut   Intent = "settlement_out" // elle rend de l'argent qu'elle devait
	Other           Intent = "other"
)

// Interpretation est la fiche rendue par le modèle, à considérer comme non fiable : chaque champ est
// contrôlé par le code avant d'être utilisé.
type Interpretation struct {
	Intent  Intent `json:"intent"`
	Product string `json:"product"`
	// Credit : l'argent n'est pas encore passé (« à crédit », « elle paiera demain », « il me doit »).
	Credit bool `json:"credit"`
	// Who : le client ou le fournisseur nommé, recopié ; vide si aucun.
	Who string `json:"who"`
	// AmountText : le morceau de la phrase qui dit le montant, recopié mot pour mot ; vide si aucun
	// ou si plusieurs montants sans lien. Le code le cherche dans la phrase puis le lit lui-même.
	AmountText string `json:"amount_text"`
	// Quantity : le nombre d'unités quand AmountText est un prix à l'unité (« 5 sacs à 20 000 chacun ») ;
	// zéro sinon. Le modèle ne multiplie jamais : le code le fait.
	Quantity int `json:"quantity"`
	// PriceBasis : le modèle dit si AmountText est le total, le prix de chaque unité, ou s'il ne sait pas.
	// C'est un avis : le code le recoupe avec la phrase et demande en cas de doute (NFR-003).
	PriceBasis PriceBasis `json:"price_basis"`
}

// PriceBasis dit à quoi correspond le montant quand une quantité est dite.
type PriceBasis string

// Valeurs de PriceBasis.
const (
	BasisTotal   PriceBasis = "total"
	BasisEach    PriceBasis = "each"
	BasisUnknown PriceBasis = "unknown"
)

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
