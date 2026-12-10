package money

import (
	"errors"
	"strconv"
)

// composer assemble les mots d'un même nombre (« deux millions cinq cent mille »).
type composer struct {
	total   Amount // parties déjà multipliées par mille ou million
	current Amount // partie en cours, inférieure à mille
	scale   Amount // dernier multiplicateur appliqué
	size    int    // nombre de mots consommés
}

// push ajoute un mot ; false signifie qu'il commence un autre nombre ou n'en est pas un.
func (c *composer) push(token string) bool {
	accepted := c.pushDigits(token) || c.pushSmall(token) || c.pushHundred(token) || c.pushScale(token)
	if accepted {
		c.size++
	}
	return accepted
}

func (c *composer) pushDigits(token string) bool {
	value, err := strconv.ParseInt(token, 10, 64)
	if err != nil {
		if !errors.Is(err, strconv.ErrRange) {
			return false
		}
		value = int64(Max) + 1
	}
	if c.current != 0 || (c.scale != 0 && Amount(value) >= c.scale) {
		return false
	}
	// Borné pour que les multiplications suivantes ne débordent jamais.
	c.current = min(Amount(value), Max+1)
	return true
}

func (c *composer) pushSmall(token string) bool {
	value, known := smallWords[token]
	if !known {
		return false
	}
	rest := c.current % 100
	if value == 20 && rest == 4 { // quatre-vingt
		c.current += 76
		return true
	}
	if rest != 0 && !canFollow(rest, value) {
		return false
	}
	c.current += value
	return true
}

// canFollow dit si value peut compléter rest : « vingt un », « soixante quinze », « dix sept ».
func canFollow(rest, value Amount) bool {
	switch rest {
	case 20, 30, 40, 50:
		return value > 0 && (value < 10 || value == 11 && rest != 20)
	case 60, 80:
		return value > 0 && value < 20
	case 10, 70, 90:
		return value >= 7 && value <= 9
	}
	return false
}

func (c *composer) pushHundred(token string) bool {
	if token != "cent" && token != "cents" || c.current >= 10 {
		return false
	}
	c.current = max(c.current, 1) * 100
	return true
}

func (c *composer) pushScale(token string) bool {
	scale, known := scaleWords[token]
	if !known || (c.scale != 0 && scale >= c.scale) {
		return false
	}
	c.total = min(c.total+max(c.current, 1)*scale, Max+1)
	c.current, c.scale = 0, scale
	return true
}

// value retourne la valeur assemblée.
func (c *composer) value() Amount { return c.total + c.current }
