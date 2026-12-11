package conversation

import (
	"strings"
	"testing"
	"time"
)

func contains(text, fragment string) bool { return strings.Contains(text, fragment) }

func dayAt(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// FR-033, D2 : une vente dite d'hier est relue avec son jour et datée d'hier.
func TestYesterdayIsReadBackAndRecordedOnThatDay(t *testing.T) {
	h := consented(t) // jeudi 10 décembre 2026
	h.expect("hier j'ai vendu 3 sacs de riz à 75 000", "Vente de 75 000 francs", "hier, mercredi 9 décembre")
	h.expect("oui", "C'est noté")
	got := h.journal()
	if len(got) != 1 || !got[0].OccurredOn.Equal(dayAt(2026, 12, 9)) || !got[0].RecordedAt.Equal(h.now) {
		t.Fatalf("journal : %+v", got)
	}
}

func TestWithoutADayTheSaleIsToday(t *testing.T) {
	for _, text := range []string{"j'ai vendu 3 sacs de riz à 75 000", "ce matin j'ai vendu pour 65 000 de poisson"} {
		h := consented(t)
		if reply := h.say(text); contains(reply, "hier") || contains(reply, "décembre") {
			t.Fatalf("%q : le jour ne se dit pas pour aujourd'hui : %q", text, reply)
		}
		h.say("oui")
		if got := h.journal(); !got[0].OccurredOn.Equal(dayAt(2026, 12, 10)) {
			t.Fatalf("%q : %+v", text, got)
		}
	}
}

func TestOtherWaysOfSayingAPastDay(t *testing.T) {
	cases := map[string]string{
		"avant-hier j'ai vendu 75 000":       "avant-hier, mardi 8 décembre",
		"lundi j'ai vendu 75 000":            "lundi 7 décembre",
		"vendredi dernier j'ai vendu 75 000": "vendredi 4 décembre",
	}
	for text, want := range cases {
		h := consented(t)
		h.expect(text, want)
	}
}

// Un jour de la semaine désigne le dernier passé : le jour même, c'est la semaine d'avant.
// La relecture donne la date, la commerçante peut donc refuser (écart assumé avec le scénario
// de rattrapage.feature qui prévoit de poser la question : à revoir avec le Lead).
func TestTheSameWeekdayMeansLastWeek(t *testing.T) {
	h := consented(t)
	h.now = time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC) // un lundi
	h.expect("lundi j'ai vendu 75 000", "lundi 30 novembre")
}

// FR-033, D2 : on ne note que ce qui est déjà passé.
func TestAFutureDayIsRefused(t *testing.T) {
	for _, text := range []string{"demain j'ai vendu 75 000", "après-demain je vends 75 000"} {
		h := consented(t)
		h.expect(text, "déjà passé")
		h.say("oui")
		if len(h.journal()) != 0 {
			t.Fatalf("%q : journal %+v", text, h.journal())
		}
	}
}

// Les mots « dernier » et « fichier » ne sont pas « hier ».
func TestHierIsOnlyTheWholeWord(t *testing.T) {
	h := consented(t)
	if reply := h.say("j'ai vendu pour 5 000 de cahiers, le dernier fichier"); contains(reply, "hier") {
		t.Fatalf("%q", reply)
	}
}

// FR-033 + FR-034 : le jour et le crédit se disent ensemble.
func TestDayAndCreditAreReadBackTogether(t *testing.T) {
	h := consented(t)
	h.expect("hier j'ai vendu 20 000 à crédit à Awa", "Vente à crédit de 20 000 francs", "hier, mercredi 9 décembre")
}
