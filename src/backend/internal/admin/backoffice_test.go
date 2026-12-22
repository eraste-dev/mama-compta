package admin

import (
	"errors"
	"testing"
)

func newBackoffice(t *testing.T) (*Backoffice, *Audit) {
	t.Helper()
	auth, _ := newAuth(t)
	audit, err := OpenAudit("")
	if err != nil {
		t.Fatal(err)
	}
	return NewBackoffice(auth, audit), audit
}

// FR-031 : connexions, échecs et déconnexions sont tracés, sans mot de passe.
func TestLoginsAreAuditedWithoutSecrets(t *testing.T) {
	office, audit := newBackoffice(t)
	_, _ = office.Login("admin", "faux-mot-de-passe-secret")
	token, err := office.Login("admin", "bon mot de passe")
	if err != nil {
		t.Fatal(err)
	}
	_ = office.Logout(token)
	events := audit.List()
	want := []string{"login:failed", "login:ok", "logout:ok"}
	if len(events) != len(want) {
		t.Fatalf("événements : %+v", events)
	}
	for i, e := range events {
		if e.Action+":"+e.Result != want[i] {
			t.Fatalf("événement %d : %+v", i, e)
		}
	}
	if events[0].Actor != unknownActor {
		t.Fatalf("l'identifiant saisi ne doit pas être gardé : %+v", events[0])
	}
}

func TestLockedLoginIsAudited(t *testing.T) {
	office, audit := newBackoffice(t)
	for range maxFailures {
		_, _ = office.Login("admin", "faux")
	}
	if _, err := office.Login("admin", "bon mot de passe"); !errors.Is(err, ErrLocked) {
		t.Fatalf("%v", err)
	}
	events := audit.List()
	if last := events[len(events)-1]; last.Result != "refused" || last.Detail != "locked" {
		t.Fatalf("dernier événement : %+v", last)
	}
}

func TestActorComesFromTheSession(t *testing.T) {
	office, _ := newBackoffice(t)
	token, _ := office.Login("admin", "bon mot de passe")
	if who, ok := office.Actor(token); !ok || who != "admin" {
		t.Fatalf("%q %v", who, ok)
	}
	if _, ok := office.Actor("faux"); ok {
		t.Fatal("jeton inconnu accepté")
	}
}
