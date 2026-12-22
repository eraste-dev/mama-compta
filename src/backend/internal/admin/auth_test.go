package admin

import (
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func newAuth(t *testing.T) (*Authenticator, *clock) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("bon mot de passe"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	c := &clock{now: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)}
	return NewAuthenticator("admin", hash, c.Now), c
}

// FR-028, NFR-005.
func TestLoginOpensASessionForTheRightPassword(t *testing.T) {
	auth, _ := newAuth(t)
	token, err := auth.Login("admin", "bon mot de passe")
	if err != nil || token == "" {
		t.Fatalf("%q %v", token, err)
	}
	if who, ok := auth.Actor(token); !ok || who != "admin" {
		t.Fatalf("acteur : %q %v", who, ok)
	}
}

func TestWrongPasswordOrUserIsRefusedTheSameWay(t *testing.T) {
	auth, _ := newAuth(t)
	for _, c := range [][2]string{{"admin", "faux"}, {"autre", "bon mot de passe"}, {"", ""}} {
		if _, err := auth.Login(c[0], c[1]); !errors.Is(err, ErrBadCredentials) {
			t.Fatalf("%v : %v", c, err)
		}
	}
}

func TestUnknownTokenIsNotASession(t *testing.T) {
	auth, _ := newAuth(t)
	if _, ok := auth.Actor("inconnu"); ok {
		t.Fatal("un jeton inconnu ne doit pas ouvrir l'accès")
	}
	if _, ok := auth.Actor(""); ok {
		t.Fatal("un jeton vide ne doit pas ouvrir l'accès")
	}
}

func TestSessionExpiresAfterInactivity(t *testing.T) {
	auth, clk := newAuth(t)
	token, _ := auth.Login("admin", "bon mot de passe")
	clk.now = clk.now.Add(sessionIdle + time.Minute)
	if _, ok := auth.Actor(token); ok {
		t.Fatal("la session aurait dû expirer")
	}
}

func TestSessionIsExtendedByUse(t *testing.T) {
	auth, clk := newAuth(t)
	token, _ := auth.Login("admin", "bon mot de passe")
	for range 3 {
		clk.now = clk.now.Add(sessionIdle - time.Minute)
		if _, ok := auth.Actor(token); !ok {
			t.Fatal("une session utilisée doit rester ouverte")
		}
	}
}

func TestLogoutEndsTheSession(t *testing.T) {
	auth, _ := newAuth(t)
	token, _ := auth.Login("admin", "bon mot de passe")
	auth.Logout(token)
	if _, ok := auth.Actor(token); ok {
		t.Fatal("la session aurait dû se fermer")
	}
}

// NFR-005 : essais répétés bloqués, même avec le bon mot de passe.
func TestRepeatedFailuresLockLogin(t *testing.T) {
	auth, clk := newAuth(t)
	for range maxFailures {
		_, _ = auth.Login("admin", "faux")
	}
	if _, err := auth.Login("admin", "bon mot de passe"); !errors.Is(err, ErrLocked) {
		t.Fatalf("attendu verrouillé : %v", err)
	}
	clk.now = clk.now.Add(lockDuration + time.Second)
	if _, err := auth.Login("admin", "bon mot de passe"); err != nil {
		t.Fatalf("le verrou aurait dû tomber : %v", err)
	}
}

func TestSuccessResetsTheFailureCount(t *testing.T) {
	auth, _ := newAuth(t)
	for range maxFailures - 1 {
		_, _ = auth.Login("admin", "faux")
	}
	_, _ = auth.Login("admin", "bon mot de passe")
	_, _ = auth.Login("admin", "faux")
	if _, err := auth.Login("admin", "bon mot de passe"); err != nil {
		t.Fatalf("le compteur aurait dû repartir de zéro : %v", err)
	}
}
