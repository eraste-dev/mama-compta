package confirmation

import (
	"errors"
	"strings"
	"time"
	"unicode"

	"mamancompta/internal/money"
)

// Listes fermées : toute autre tournure fait redemander plutôt que risquer une écriture.
// Les listes de base servent aussi aux actions irréversibles (AnswerStrict) ; les listes élargies
// ajoutent les façons écrites courantes de dire oui ou non (« wi », « correct », « nan »…).
var (
	baseYes    = map[string]bool{"oui": true, "ouais": true, "d'accord": true, "exactement": true}
	baseNo     = map[string]bool{"non": true, "annule": true, "annulez": true, "annuler": true}
	baseFiller = map[string]bool{"c'est": true, "ça": true, "bon": true, "merci": true,
		"je": true, "suis": true}

	yesWords = merged(baseYes, "wi", "ouai", "ouaip", "ok", "okay", "confirmé", "confirme", "correct", "exact", "parfait")
	noWords  = merged(baseNo, "nan", "nn")
	// Des mots qui n'engagent à rien : « oui c'est bien ça », « oui cé ça » (écrit comme on parle), « oui svp ».
	fillerWords = merged(baseFiller, "bien", "cé", "sé", "svp", "s'il", "vous", "plaît")
)

// merged retourne une nouvelle liste : la base plus les mots ajoutés (la base n'est jamais modifiée).
func merged(base map[string]bool, extra ...string) map[string]bool {
	out := make(map[string]bool, len(base)+len(extra))
	for word := range base {
		out[word] = true
	}
	for _, word := range extra {
		out[word] = true
	}
	return out
}

// New ouvre une demande de confirmation valable jusqu'à expiresAt.
func New(amount money.Amount, expiresAt time.Time) Pending {
	return Pending{State: Awaiting, Amount: amount, ExpiresAt: expiresAt}
}

// Reply applique la réponse reçue à l'instant now et retourne une nouvelle valeur (FR-008).
// Un montant dans la réponse est une correction : il faudra reconfirmer.
func (p Pending) Reply(text string, now time.Time) Pending {
	if p.State != Awaiting {
		return p
	}
	if now.After(p.ExpiresAt) {
		p.State = Expired
		return p
	}
	amount, err := money.Parse(text)
	if err == nil {
		p.Amount = amount
		return p
	}
	if errors.Is(err, money.ErrNoAmount) {
		p.State = Answer(text)
	}
	return p
}

// Answer classe un « oui » ou un « non » ; Awaiting signifie « pas compris ».
func Answer(text string) State {
	if isYesPhrase(text) {
		return Confirmed
	}
	return classify(text, yesWords, noWords, fillerWords)
}

// yesPhrases : « c'est ça » dit seul vaut « oui », mais pas ses mots pris un à un (« c'est pas ça » reste incompris).
var yesPhrases = map[string]bool{"c'est ça": true, "cé ça": true, "sé ça": true, "c'est bien ça": true, "c'est cela": true}

func isYesPhrase(text string) bool {
	words := strings.FieldsFunc(strings.ToLower(strings.ReplaceAll(text, "’", "'")), isSeparator)
	return yesPhrases[strings.Join(words, " ")]
}

// AnswerStrict n'accepte que les mots de base : pour les actions irréversibles comme l'effacement (FR-019),
// où un « ok » ou un « correct » ambigu ne doit pas suffire.
func AnswerStrict(text string) State { return classify(text, baseYes, baseNo, baseFiller) }

func classify(text string, yesList, noList, fillerList map[string]bool) State {
	words := strings.FieldsFunc(strings.ToLower(strings.ReplaceAll(text, "’", "'")), isSeparator)
	var yes, no int
	for _, word := range words {
		switch {
		case yesList[word]:
			yes++
		case noList[word]:
			no++
		case !fillerList[word]:
			return Awaiting
		}
	}
	switch {
	case yes > 0 && no == 0:
		return Confirmed
	case no > 0 && yes == 0:
		return Cancelled
	}
	return Awaiting
}

func isSeparator(r rune) bool { return !unicode.IsLetter(r) && r != '\'' }
