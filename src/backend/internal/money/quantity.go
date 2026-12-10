package money

// Quantity retourne la quantité dite avant un montant (« 3 sacs … 75 000 »), FR-004.
// ok est faux si la phrase ne contient pas exactement une quantité puis un montant.
func Quantity(text string) (quantity Amount, ok bool) {
	tokens, err := tokenize(text)
	if err != nil {
		return 0, false
	}
	var found []number
	for _, n := range scan(tokens) {
		if !n.isArticle {
			found = append(found, n)
		}
	}
	if len(found) != 2 || found[0].value >= ambiguousBelow || found[1].value < ambiguousBelow {
		return 0, false
	}
	return found[0].value, true
}
