package account_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"mamancompta/internal/account"
	"mamancompta/internal/account/accounttest"
)

type notes struct{ got []string }

func (n *notes) Note(actor, action string) error { n.got = append(n.got, actor+":"+action); return nil }

type harness struct {
	svc  *account.Service
	repo *accounttest.Memory
	now  time.Time
	log  *notes
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{repo: accounttest.NewMemory(), now: time.Unix(1_700_000_000, 0).UTC(), log: &notes{}}
	svc, err := account.NewService(account.Deps{
		Repo: h.repo, Secret: []byte(strings.Repeat("s", 40)), Now: func() time.Time { return h.now },
		Audit: h.log, Cost: bcrypt.MinCost,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.svc = svc
	return h
}

const phone, password = "07 00 00 00 01", "un-mot-de-passe"

func (h *harness) register(merchant, number, pass string) error {
	return h.svc.Register(context.Background(), account.Registration{MerchantID: merchant, Phone: number, Password: pass, Source: "src"})
}

func (h *harness) login(number, pass string) (string, error) {
	return h.svc.Login(context.Background(), account.Credentials{Phone: number, Password: pass, Source: "src"})
}

// FR-037 : on se connecte avec ce qu'on a donné et on retrouve le même identifiant.
func TestRegisterThenLoginGivesTheSameMerchant(t *testing.T) {
	h := newHarness(t)
	if err := h.register("m1", phone, password); err != nil {
		t.Fatal(err)
	}
	if got, err := h.login("+225 0700000001", password); err != nil || got != "m1" {
		t.Fatalf("connexion : %q, %v", got, err)
	}
}

// FR-037 : rien de lisible en base.
func TestStoredRecordHoldsNoReadableSecret(t *testing.T) {
	h := newHarness(t)
	_ = h.register("m1", phone, password)
	records, _ := h.repo.List(context.Background())
	r := records[0]
	for _, stored := range []string{string(r.PhoneCipher), r.PhoneHash, r.PasswordHash} {
		if strings.Contains(stored, "0700000001") || strings.Contains(stored, password) {
			t.Fatalf("donnée lisible en base : %q", stored)
		}
	}
}

func TestWrongPasswordAndUnknownNumberGiveTheSameError(t *testing.T) {
	h := newHarness(t)
	_ = h.register("m1", phone, password)
	_, wrong := h.login(phone, "mauvais-mot-de-passe")
	_, unknown := h.login("0799999999", password)
	_, malformed := h.login("abc", password)
	for _, err := range []error{wrong, unknown, malformed} {
		if !errors.Is(err, account.ErrBadCredentials) {
			t.Fatalf("erreur : %v", err)
		}
	}
}

func TestFiveFailuresLockTheNumberEvenWithTheRightPassword(t *testing.T) {
	h := newHarness(t)
	_ = h.register("m1", phone, password)
	for range 5 {
		_, _ = h.login(phone, "mauvais-mot-de-passe")
	}
	if _, err := h.login(phone, password); !errors.Is(err, account.ErrLocked) {
		t.Fatalf("devait être bloqué : %v", err)
	}
	h.now = h.now.Add(16 * time.Minute)
	if got, err := h.login(phone, password); err != nil || got != "m1" {
		t.Fatalf("après la fenêtre : %q, %v", got, err)
	}
}

func TestRegisterRefusals(t *testing.T) {
	h := newHarness(t)
	_ = h.register("m1", phone, password)
	cases := map[string]struct {
		merchant, number, pass string
		want                   error
	}{
		"numéro déjà pris":      {"m2", phone, password, account.ErrTaken},
		"déjà un compte":        {"m1", "0700000002", password, account.ErrHasAccount},
		"numéro invalide":       {"m2", "123", password, account.ErrInvalidPhone},
		"mot de passe court":    {"m2", "0700000003", "1234567", account.ErrWeakPassword},
		"mot de passe = numéro": {"m2", "0700000003", "0700000003", account.ErrWeakPassword},
	}
	for name, c := range cases {
		if err := h.register(c.merchant, c.number, c.pass); !errors.Is(err, c.want) {
			t.Errorf("%s : erreur %v, attendu %v", name, err, c.want)
		}
	}
}

func TestTooManyRegistrationsFromOneSourceAreRefused(t *testing.T) {
	h := newHarness(t)
	var last error
	for range 11 {
		last = h.register("m", "123", password)
	}
	if !errors.Is(last, account.ErrLocked) {
		t.Fatalf("la 11e demande devait être limitée : %v", last)
	}
}

// FR-038 : l'administrateur bloque, la connexion est refusée seulement avec le bon mot de passe.
func TestBlockedAccountCannotLogInAndTheActionIsNoted(t *testing.T) {
	h := newHarness(t)
	_ = h.register("m1", phone, password)
	views, err := h.svc.List(context.Background())
	if err != nil || len(views) != 1 {
		t.Fatalf("liste : %+v, %v", views, err)
	}
	if views[0].PhoneHint != "+225 •• •• •• •• 01" || strings.Contains(views[0].Ref, "m1") {
		t.Fatalf("vue : %+v", views[0])
	}
	if err := h.svc.Block(context.Background(), views[0].Ref, true, "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.login(phone, password); !errors.Is(err, account.ErrBlocked) {
		t.Fatalf("devait être bloqué : %v", err)
	}
	if _, err := h.login(phone, "mauvais-mot-de-passe"); !errors.Is(err, account.ErrBadCredentials) {
		t.Fatalf("un mauvais mot de passe ne révèle pas le blocage : %v", err)
	}
	_ = h.svc.Block(context.Background(), views[0].Ref, false, "admin")
	if got, err := h.login(phone, password); err != nil || got != "m1" {
		t.Fatalf("après déblocage : %q, %v", got, err)
	}
	if strings.Join(h.log.got, ",") != "admin:block,admin:unblock" {
		t.Fatalf("journal : %v", h.log.got)
	}
}

func TestBlockUnknownReference(t *testing.T) {
	h := newHarness(t)
	if err := h.svc.Block(context.Background(), "0123456789abcdef", true, "admin"); !errors.Is(err, account.ErrNotFound) {
		t.Fatalf("erreur : %v", err)
	}
}

func TestMemoryHonoursTheRepositoryContract(t *testing.T) {
	accounttest.RunRepositoryContract(t, func(*testing.T) account.Repository { return accounttest.NewMemory() })
}
