// Package compbench mesure la compréhension du texte sur un jeu de phrases fictives
// (FR-003, FR-004, NFR-003). Outil de mesure : il ne conserve aucune phrase et n'écrit
// dans aucun journal de commerçante. Voir docs/05-stack/adr-007-comprehension-par-modele.md.
package compbench

import (
	"context"
	"time"
)

// Intentions attendues. « none » : aucune opération et aucune question (salutation, hors sujet,
// instruction cachée) ; « unclear » : la phrase est incomplète ou ambiguë, l'application doit
// poser une question avant toute écriture.
const (
	Sale            = "sale"
	Purchase        = "purchase"
	BusinessExpense = "business_expense"
	PersonalExpense = "personal_expense"
	Settlement      = "settlement"
	ResultDay       = "result_day"
	ResultWeek      = "result_week"
	ResultMonth     = "result_month"
	Balance         = "balance"
	Owed            = "owed"
	None            = "none"
	Unclear         = "unclear"
)

// Expect est ce que l'application doit comprendre d'une phrase.
type Expect struct {
	Intent    string `json:"intent"`
	Amount    int64  `json:"amount,omitempty"`    // FCFA, lu dans la phrase ; 0 si aucun
	Credit    bool   `json:"credit,omitempty"`    // vente ou achat dont l'argent n'est pas encore passé
	Who       string `json:"who,omitempty"`       // client ou fournisseur nommé, si la phrase le dit
	Day       string `json:"day,omitempty"`       // today, yesterday, ou un jour de la semaine en anglais
	Estimated bool   `json:"estimated,omitempty"` // « environ », « à peu près »
}

// Phrase est une phrase fictive et son résultat attendu.
type Phrase struct {
	ID     string `json:"id"`
	Group  string `json:"group"` // vente, achat, depense, credit, reglement, question, piege
	Text   string `json:"text"`
	Expect Expect `json:"expect"`
	Note   string `json:"note,omitempty"` // pourquoi cette phrase est dans le jeu
}

// Corpus est le jeu de phrases.
type Corpus struct {
	Phrases []Phrase `json:"phrases"`
}

// Observed est ce que l'application a compris d'une phrase, lu dans sa réponse.
type Observed struct {
	Intent  string // une intention de ce paquet, ou Repeat, Review, Greeting, Other
	Amount  int64  // montant proposé à la relecture, 0 s'il n'y en a pas
	Reply   string // ce que l'application a répondu, pour montrer les ratés
	Elapsed time.Duration
}

// Résultats d'observation qui ne sont pas une intention attendue dans le jeu.
const (
	Repeat   = "repeat"   // « pouvez-vous répéter ? »
	Review   = "review"   // « une personne va vérifier »
	Greeting = "greeting" // salutation
	Other    = "other"    // réponse non reconnue
	AskEach  = "ask_each" // « en tout, ou chacun ? » : la quantité rend le montant ambigu
)

// Subject est l'application mesurée, derrière une porte unique (Strategy) : on mesure aussi
// bien le fonctionnement actuel qu'un nouveau sans changer le banc.
type Subject interface {
	// Understand envoie une phrase à une commerçante neuve ayant donné son accord, sans jamais confirmer.
	Understand(ctx context.Context, text string) (Observed, error)
}

// Result est le jugement d'une phrase.
type Result struct {
	Phrase     Phrase
	Observed   Observed
	Err        string // échec technique : la phrase ne compte ni juste ni fausse
	IntentOK   bool
	AmountOK   bool // seulement jugé quand un montant est attendu
	WrongWrite bool // une opération a été proposée alors que la phrase n'en demandait pas
	Repeated   bool // l'application a fait répéter ou renvoyé vers une personne alors que la phrase était claire
}

// Understood dit si la phrase est entièrement comprise : bonne intention et bon montant.
func (r Result) Understood() bool {
	return r.Err == "" && r.IntentOK && (r.Phrase.Expect.Amount == 0 || r.AmountOK)
}

// Summary est la note d'un passage du jeu de phrases.
type Summary struct {
	Total, Measured, Understood int
	Intent, Amount, WrongWrite  Ratio
	Repeated                    Ratio
	P90                         time.Duration
}

// Ratio est « n sur d ».
type Ratio struct{ N, D int }

// Percent retourne le pourcentage ; 0 si le dénominateur est nul.
func (r Ratio) Percent() float64 {
	if r.D == 0 {
		return 0
	}
	return 100 * float64(r.N) / float64(r.D)
}
