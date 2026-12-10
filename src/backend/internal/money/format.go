package money

import (
	"strconv"
	"strings"
)

const groupSize = 3

// String écrit le montant avec les milliers séparés par une espace (« 75 000 »).
func (a Amount) String() string {
	digits := strconv.FormatInt(int64(a), 10)
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign, digits = "-", digits[1:]
	}
	for i := len(digits) - groupSize; i > 0; i -= groupSize {
		digits = digits[:i] + " " + digits[i:]
	}
	return sign + digits
}
