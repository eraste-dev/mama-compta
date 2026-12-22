package conversation

import (
	"regexp"
	"time"
)

// Le jour dit (FR-033, D2). Un mot de jour absent veut dire aujourd'hui. La relecture donne
// toujours la date complète : si le jour compris n'est pas le bon, la commerçante refuse.
var (
	// L'ordre compte : « avant-hier » avant « hier », « après-demain » avant « demain ».
	dayWords = regexp.MustCompile(
		`\b(après-demain|demain|avant-hier|hier|yèr|yer|lundi|mardi|mercredi|jeudi|vendredi|samedi|dimanche)\b`)
	// « Elle me paiera demain » promet un paiement, elle ne date pas la vente à demain (FR-034).
	promisedPayment = regexp.MustCompile(`\bpaie(?:ra)? (?:demain|plus tard)\b`)
	weekdays        = map[string]time.Weekday{
		"lundi": time.Monday, "mardi": time.Tuesday, "mercredi": time.Wednesday,
		"jeudi": time.Thursday, "vendredi": time.Friday, "samedi": time.Saturday, "dimanche": time.Sunday,
	}
)

// spokenDay lit le jour dit dans la phrase. Sans mot de jour, c'est today.
// future est vrai pour « demain » et « après-demain » : on ne note que ce qui est passé.
func spokenDay(text string, today time.Time) (day time.Time, future bool) {
	word := dayWords.FindString(promisedPayment.ReplaceAllString(text, " "))
	switch word {
	case "":
		return today, false
	case "demain", "après-demain":
		return today, true
	case "hier", "yèr", "yer": // « yèr » : hier écrit comme on le dit
		return today.AddDate(0, 0, -1), false
	case "avant-hier":
		return today.AddDate(0, 0, -2), false
	}
	// Un jour de la semaine est le dernier passé ; le jour même, c'est la semaine d'avant.
	back := (int(today.Weekday()) - int(weekdays[word]) + 7) % 7
	if back == 0 {
		back = 7
	}
	return today.AddDate(0, 0, -back), false
}

// today est le début du jour courant, en UTC (heure d'Abidjan).
func (e *Engine) today() time.Time {
	year, month, day := e.now().UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
