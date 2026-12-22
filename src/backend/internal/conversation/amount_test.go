package conversation

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
)

const askAmount = "Quel est le montant"

// FR-004, FR-006 : une opération comprise sans montant fait demander le montant.
func TestOperationWithoutAmountAsksForIt(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu des bananes", askAmount)
	if got := h.engine.Expectation("m1"); got != (Expectation{}) {
		t.Fatalf("aucune carte ni bouton avant le montant : %+v", got)
	}
	h.expect("cinquante mille", "Vente", "50 000")
	h.expect("oui", "noté")
	got := h.journal()
	if len(got) != 1 || got[0].Kind != entries.Sale || got[0].Amount != 50_000 || got[0].Label != "bananes" {
		t.Fatalf("journal : %+v", got)
	}
}

func TestAmountAnswerKeepsTheKindHeard(t *testing.T) {
	h := consented(t)
	h.expect("j'ai acheté du poisson", askAmount)
	h.expect("20 000", "Achat", "20 000")
}

// FR-005 : le montant donné après coup peut être ambigu.
func TestAmbiguousAmountAnswerAsksTheScale(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu des bananes", askAmount)
	h.expect("50 bananes", "50 mille ou 50 francs ?")
	h.expect("mille", "50 000")
}

// FR-007 : on peut refuser, et l'écriture n'a jamais lieu.
func TestRefusingTheAmountQuestionClosesIt(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu des bananes", askAmount)
	h.expect("non", "rien noté")
	if got := h.engine.Expectation("m1"); got != (Expectation{}) {
		t.Fatalf("attente : %+v", got)
	}
	h.expect("bonjour", "Bonjour")
	if len(h.journal()) != 0 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

func TestUnclearAnswerToTheAmountQuestionAsksAgain(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu des bananes", askAmount)
	h.expect("euh je ne sais pas", askAmount)
	h.expect("5000", "5 000")
}

func TestNewOperationReplacesTheAmountQuestion(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu des bananes", askAmount)
	h.expect("j'ai acheté du riz à 2000", "Achat", "2 000")
}

func TestAmountQuestionExpires(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu des bananes", askAmount)
	h.now = h.now.Add(time.Hour)
	h.expect("5000", "répéter")
	if len(h.journal()) != 0 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

// FR-003 : le français parlé emploie souvent le présent (« je vends », « j'achète »).
func TestPresentTenseIsUnderstood(t *testing.T) {
	cases := map[string]struct {
		phrase string
		kind   entries.Kind
	}{
		"je vends":    {"je vends des bananes à 2000", entries.Sale},
		"je vends 3":  {"je vends 3 sacs de riz à 75 000", entries.Sale},
		"j'achète":    {"j'achète du poisson à 20 000", entries.Purchase},
		"j'ai payé":   {"j'ai payé 2 000 de transport", entries.BusinessExpense},
		"je paie":     {"je paie 2 000 de transport", entries.BusinessExpense},
		"vente nom":   {"une vente de 5000", entries.Sale},
		"vends+ponct": {"je vends, 5000 de riz", entries.Sale},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			h := consented(t)
			h.say(c.phrase)
			h.say("oui")
			if got := h.journal(); len(got) != 1 || got[0].Kind != c.kind {
				t.Fatalf("%q → %+v", c.phrase, got)
			}
		})
	}
}

// « vendredi » contient « vend » : ce n'est pas une vente.
func TestFridayIsNotASale(t *testing.T) {
	h := consented(t)
	h.expect("c'est vendredi", "répéter")
}
