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
