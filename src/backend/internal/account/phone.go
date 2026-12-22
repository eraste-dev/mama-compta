package account

import (
	"strings"
	"unicode"
)

const (
	countryCode  = "225"
	localDigits  = 10
	phoneDisplay = "+225 •• •• •• •• "
)

// Normalize ramène un numéro ivoirien à la forme « +225 » suivie de 10 chiffres.
// Accepte les espaces, points, tirets, parenthèses, et les préfixes « +225 », « 00225 » ou « 225 ».
// Erreur : ErrInvalidPhone si ce ne sont pas exactement 10 chiffres (hors indicatif).
func Normalize(phone string) (string, error) {
	var digits strings.Builder
	for i, r := range strings.TrimSpace(phone) {
		switch {
		case unicode.IsDigit(r) && r < 128:
			digits.WriteRune(r)
		case r == '+' && i == 0, strings.ContainsRune(" .-()", r):
		default:
			return "", ErrInvalidPhone
		}
	}
	local := stripCountry(digits.String())
	if len(local) != localDigits {
		return "", ErrInvalidPhone
	}
	return "+" + countryCode + local, nil
}

// Mask montre un numéro normalisé sans ses chiffres sensibles : seuls les deux derniers restent.
func Mask(normalized string) string {
	if len(normalized) < 2 {
		return phoneDisplay
	}
	return phoneDisplay + normalized[len(normalized)-2:]
}

// stripCountry retire l'indicatif « 225 » ou « 00225 » quand il est présent devant 10 chiffres.
func stripCountry(digits string) string {
	for _, prefix := range []string{"00" + countryCode, countryCode} {
		if strings.HasPrefix(digits, prefix) && len(digits) == len(prefix)+localDigits {
			return digits[len(prefix):]
		}
	}
	return digits
}
