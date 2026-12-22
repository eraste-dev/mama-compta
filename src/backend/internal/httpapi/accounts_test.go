package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/account"
)

// fakeAccounts répond selon ce qu'on lui demande de renvoyer.
type fakeAccounts struct {
	registerErr, loginErr, blockErr error
	registered                      []account.Registration
	blocked                         map[string]bool
	actor                           string
}

func (f *fakeAccounts) Register(_ context.Context, req account.Registration) error {
	f.registered = append(f.registered, req)
	return f.registerErr
}
func (f *fakeAccounts) Login(context.Context, account.Credentials) (string, error) {
	return "m-connectee", f.loginErr
}
func (f *fakeAccounts) List(context.Context) ([]account.View, error) {
	return []account.View{{Ref: "0123456789abcdef", PhoneHint: "+225 •• •• •• •• 01", CreatedAt: time.Unix(0, 0)}}, nil
}
func (f *fakeAccounts) Block(_ context.Context, ref string, blocked bool, actor string) error {
	f.blocked, f.actor = map[string]bool{ref: blocked}, actor
	return f.blockErr
}

func accountRouter(f *fakeAccounts) http.Handler {
	return NewRouter(Config{Administration: &fakeAdmin{}, Accounts: f, Registry: &fakeRegistry{issued: map[string]bool{"m1": true}}})
}

const registerBody = `{"merchantId":"m1","phone":"07 00 00 00 01","password":"un-mot-de-passe"}`

func post(router http.Handler, path, body string) (int, string) {
	response := call(router, http.MethodPost, path, body)
	return response.Code, response.Body.String()
}

// FR-037 : sans service de comptes, les adresses n'existent pas.
func TestAccountRoutesAreAbsentWithoutService(t *testing.T) {
	if code, _ := post(newTestRouter(), "/api/accounts", registerBody); code != http.StatusNotFound {
		t.Fatalf("code : %d", code)
	}
}

func TestAccountIsCreatedForAKnownMerchant(t *testing.T) {
	f := &fakeAccounts{}
	code, _ := post(accountRouter(f), "/api/accounts", registerBody)
	if code != http.StatusCreated || len(f.registered) != 1 || f.registered[0].MerchantID != "m1" {
		t.Fatalf("code %d, demandes %+v", code, f.registered)
	}
}

func TestAccountForAnUnknownMerchantIsRefusedLikeAnyOtherCall(t *testing.T) {
	f := &fakeAccounts{}
	body := strings.Replace(registerBody, `"m1"`, `"devine-1"`, 1)
	if code, _ := post(accountRouter(f), "/api/accounts", body); code != http.StatusNotFound || len(f.registered) != 0 {
		t.Fatalf("code %d, demandes %+v", code, f.registered)
	}
}

func TestAccountRefusalsHaveClearCodes(t *testing.T) {
	cases := map[string]struct {
		err    error
		status int
	}{
		"invalid_phone": {account.ErrInvalidPhone, http.StatusBadRequest},
		"weak_password": {account.ErrWeakPassword, http.StatusBadRequest},
		"taken":         {account.ErrTaken, http.StatusConflict},
		"has_account":   {account.ErrHasAccount, http.StatusConflict},
		"locked":        {account.ErrLocked, http.StatusTooManyRequests},
	}
	for code, c := range cases {
		status, body := post(accountRouter(&fakeAccounts{registerErr: c.err}), "/api/accounts", registerBody)
		if status != c.status || !strings.Contains(body, `"error":"`+code+`"`) {
			t.Errorf("%s : %d %s", code, status, body)
		}
	}
}

func TestAnUnexpectedFailureDoesNotLeakDetails(t *testing.T) {
	status, body := post(accountRouter(&fakeAccounts{registerErr: context.DeadlineExceeded}), "/api/accounts", registerBody)
	if status != http.StatusInternalServerError || strings.Contains(body, "deadline") {
		t.Fatalf("%d %s", status, body)
	}
}

func TestLoginReturnsTheMerchantID(t *testing.T) {
	status, body := post(accountRouter(&fakeAccounts{}), "/api/accounts/login", `{"phone":"0700000001","password":"un-mot-de-passe"}`)
	if status != http.StatusOK || !strings.Contains(body, `"merchantId":"m-connectee"`) {
		t.Fatalf("%d %s", status, body)
	}
}

func TestLoginRefusals(t *testing.T) {
	for code, err := range map[string]error{"bad_credentials": account.ErrBadCredentials, "locked": account.ErrLocked, "blocked": account.ErrBlocked} {
		status, body := post(accountRouter(&fakeAccounts{loginErr: err}), "/api/accounts/login", `{"phone":"0700000001","password":"x"}`)
		if status < 400 || !strings.Contains(body, `"error":"`+code+`"`) || strings.Contains(body, "m-connectee") {
			t.Errorf("%s : %d %s", code, status, body)
		}
	}
}

func TestInvalidAccountBodiesAreRefused(t *testing.T) {
	router := accountRouter(&fakeAccounts{})
	for _, body := range []string{`{}`, `{"merchantId":"M 1!","phone":"1","password":"x"}`, `{"phone":"1"}`} {
		if code, _ := post(router, "/api/accounts", body); code != http.StatusBadRequest {
			t.Errorf("%s : %d", body, code)
		}
	}
}

// FR-038 : seul l'administrateur connecté voit et bloque les comptes ; il ne voit jamais l'identifiant ni le numéro.
func TestAccountAdminRoutesRefuseAnonymousCalls(t *testing.T) {
	router := accountRouter(&fakeAccounts{})
	if r := (adminRequest{method: http.MethodGet, path: "/api/admin/accounts"}).send(router); r.Code != http.StatusUnauthorized {
		t.Fatalf("liste : %d", r.Code)
	}
	if r := (adminRequest{method: http.MethodPost, path: "/api/admin/accounts/0123456789abcdef/block", body: "{}"}).send(router); r.Code != http.StatusUnauthorized {
		t.Fatalf("blocage : %d", r.Code)
	}
}

func TestAdminSeesMaskedAccountsOnly(t *testing.T) {
	r := (adminRequest{method: http.MethodGet, path: "/api/admin/accounts", cookie: "jeton-valide"}).send(accountRouter(&fakeAccounts{}))
	body := r.Body.String()
	if r.Code != http.StatusOK || !strings.Contains(body, "•• 01") || strings.Contains(body, "m1") || strings.Contains(body, "0700000001") {
		t.Fatalf("%d %s", r.Code, body)
	}
}

func TestAdminBlocksAndUnblocksWithItsName(t *testing.T) {
	f := &fakeAccounts{}
	router := accountRouter(f)
	r := (adminRequest{method: http.MethodPost, path: "/api/admin/accounts/0123456789abcdef/block", body: "{}", cookie: "jeton-valide"}).send(router)
	if r.Code != http.StatusOK || !f.blocked["0123456789abcdef"] || f.actor != "admin" {
		t.Fatalf("%d %+v %s", r.Code, f.blocked, f.actor)
	}
	(adminRequest{method: http.MethodPost, path: "/api/admin/accounts/0123456789abcdef/unblock", body: "{}", cookie: "jeton-valide"}).send(router)
	if f.blocked["0123456789abcdef"] {
		t.Fatal("devait être débloqué")
	}
}

func TestAdminRefusesAMalformedReferenceAndAnUnknownOne(t *testing.T) {
	router := accountRouter(&fakeAccounts{blockErr: account.ErrNotFound})
	bad := (adminRequest{method: http.MethodPost, path: "/api/admin/accounts/m1/block", body: "{}", cookie: "jeton-valide"}).send(router)
	unknown := (adminRequest{method: http.MethodPost, path: "/api/admin/accounts/0123456789abcdef/block", body: "{}", cookie: "jeton-valide"}).send(router)
	if bad.Code != http.StatusBadRequest || unknown.Code != http.StatusNotFound {
		t.Fatalf("%d %d", bad.Code, unknown.Code)
	}
}

// Un appelant ne choisit pas son adresse : un en-tête X-Forwarded-For ne contourne pas la limitation des essais.
func TestForwardedHeaderDoesNotChangeTheSource(t *testing.T) {
	f := &fakeAccounts{}
	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/accounts", strings.NewReader(registerBody))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Forwarded-For", "203.0.113.9")
	accountRouter(f).ServeHTTP(httptest.NewRecorder(), request)
	if len(f.registered) != 1 || strings.Contains(f.registered[0].Source, "203.0.113.9") {
		t.Fatalf("adresse retenue : %+v", f.registered)
	}
}
