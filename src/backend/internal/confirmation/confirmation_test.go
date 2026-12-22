package confirmation

import (
	"testing"
	"time"
)

var start = time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)

func TestReply(t *testing.T) {
	cases := []struct {
		text   string
		state  State
		amount int64
	}{
		{"oui", Confirmed, 75_000},
		{"Oui, c'est bon.", Confirmed, 75_000},
		{"d'accord", Confirmed, 75_000},
		{"non", Cancelled, 75_000},
		{"annulez", Cancelled, 75_000},
		{"non, c'est 57 000", Awaiting, 57_000},
		{"oui mais c'est 57 000", Awaiting, 57_000},
		{"peut-être", Awaiting, 75_000},
		{"non oui", Awaiting, 75_000},
		{"oui non", Awaiting, 75_000},
		{"c'est pas bon", Awaiting, 75_000},
		// Façons écrites de dire oui ou non, relevées par les parcours de bout en bout du 19/12.
		{"Oui, c'est correct", Confirmed, 75_000},
		{"Oui c'est bien ça", Confirmed, 75_000},
		{"oui  cé ça", Confirmed, 75_000},
		{"wi 🙏", Confirmed, 75_000},
		{"Confirmé", Confirmed, 75_000},
		{"ok", Confirmed, 75_000},
		{"cé ça", Confirmed, 75_000},
		{"C'est ça !", Confirmed, 75_000},
		{"c'est pas ça", Awaiting, 75_000},
		{"nan", Cancelled, 75_000},
		{"non, annule", Cancelled, 75_000},
		{"oui mais pas bien", Awaiting, 75_000},
		{"ce n'est pas correct", Awaiting, 75_000},
		{"non, c'est 57", Awaiting, 75_000},
		{"", Awaiting, 75_000},
	}
	for _, c := range cases {
		got := New(75_000, start.Add(time.Hour)).Reply(c.text, start)
		if got.State != c.state || int64(got.Amount) != c.amount {
			t.Errorf("Reply(%q) = %v %d ; attendu %v %d", c.text, got.State, got.Amount, c.state, c.amount)
		}
	}
}

func TestReplyAfterExpiryWritesNothing(t *testing.T) {
	got := New(75_000, start).Reply("oui", start.Add(time.Second))
	if got.State != Expired {
		t.Fatalf("état = %v ; attendu Expired", got.State)
	}
}

func TestFinalStatesDoNotChange(t *testing.T) {
	cancelled := New(75_000, start.Add(time.Hour)).Reply("non", start)
	if got := cancelled.Reply("oui", start); got.State != Cancelled {
		t.Fatalf("état = %v ; attendu Cancelled", got.State)
	}
}

// Un effacement est irréversible : seuls « oui », « ouais », « d'accord » et « exactement » le confirment,
// jamais les variantes écrites plus larges (FR-019).
func TestEraseAnswerStaysStrict(t *testing.T) {
	cases := map[string]State{
		"oui": Confirmed, "Oui, c'est bon.": Confirmed, "d'accord": Confirmed,
		"ok": Awaiting, "wi": Awaiting, "correct": Awaiting, "confirmé": Awaiting,
		"non": Cancelled, "nan": Awaiting, "cé ça": Awaiting, "c'est ça": Awaiting,
	}
	for text, want := range cases {
		if got := AnswerStrict(text); got != want {
			t.Errorf("AnswerStrict(%q) = %v ; attendu %v", text, got, want)
		}
	}
}
