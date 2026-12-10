package money

// scan repère tous les nombres d'une phrase découpée.
func scan(tokens []string) []number {
	var found []number
	previous := -1
	for i := 0; i < len(tokens); {
		next, end := readNumber(tokens, i)
		if end == i {
			i++
			continue
		}
		next.isAdjacent = i == previous
		found = append(found, next)
		i, previous = end, end
	}
	return found
}

// readNumber lit un nombre à partir de start et retourne la position qui le suit.
func readNumber(tokens []string, start int) (number, int) {
	var c composer
	i := start
	for i < len(tokens) {
		if tokens[i] == "et" && joinsOne(&c, tokens, i+1) {
			i++
			continue
		}
		if !c.push(tokens[i]) {
			break
		}
		i++
	}
	if c.size == 0 {
		return number{}, start
	}
	isArticle := c.size == 1 && (tokens[start] == "un" || tokens[start] == "une")
	hasUnit := i < len(tokens) && unitWords[tokens[i]]
	return number{value: c.value(), hasUnit: hasUnit, isArticle: isArticle && !hasUnit}, i
}

// joinsOne reconnaît le « et » de « vingt et un » ou « soixante et onze ».
func joinsOne(c *composer, tokens []string, next int) bool {
	if c.size == 0 || next >= len(tokens) || c.current%10 != 0 {
		return false
	}
	return tokens[next] == "un" || tokens[next] == "une" || tokens[next] == "onze"
}
