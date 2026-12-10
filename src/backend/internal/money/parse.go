package money

// ambiguousBelow : sous ce seuil, « 75 » peut vouloir dire 75 ou 75 000.
const ambiguousBelow Amount = 1_000

// Parse lit l'unique montant d'une phrase (FR-005).
//
// Erreurs : ErrNoAmount, ErrAmbiguous, ErrSeveralAmounts, ErrUnsupported, ErrOutOfRange.
// Exemple : Parse("j'ai vendu 3 sacs à 75 000") retourne 75000.
func Parse(text string) (Amount, error) {
	candidate, err := pick(text)
	if err != nil {
		return 0, err
	}
	if candidate.value <= 0 || candidate.value > Max {
		return 0, ErrOutOfRange
	}
	if candidate.value < ambiguousBelow && !candidate.hasUnit {
		return 0, ErrAmbiguous
	}
	return candidate.value, nil
}

// Candidate retourne le nombre entendu, même ambigu, pour formuler la demande de précision.
func Candidate(text string) (Amount, error) {
	found, err := pick(text)
	return found.value, err
}

// pick choisit le nombre qui désigne le montant, sans jamais trancher entre deux.
func pick(text string) (number, error) {
	tokens, err := tokenize(text)
	if err != nil {
		return number{}, err
	}
	for _, token := range tokens {
		if unsupportedWords[token] {
			return number{}, ErrUnsupported
		}
	}
	return choose(scan(tokens))
}

// choose écarte les articles, puis préfère le seul nombre d'au moins mille (les autres
// sont alors des quantités).
func choose(found []number) (number, error) {
	var all, large []number
	for _, n := range found {
		if n.isAdjacent {
			return number{}, ErrSeveralAmounts
		}
		if n.isArticle {
			continue
		}
		all = append(all, n)
		if n.value >= ambiguousBelow {
			large = append(large, n)
		}
	}
	switch {
	case len(all) == 0:
		return number{}, ErrNoAmount
	case len(all) == 1:
		return all[0], nil
	case len(large) == 1 && all[0].value < ambiguousBelow:
		return large[0], nil
	}
	return number{}, ErrSeveralAmounts
}
