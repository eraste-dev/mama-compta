package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mamancompta/internal/admin"
)

// fakeAdmin remplace le back-office : seules les réponses de la couche web sont testées.
type fakeAdmin struct {
	loginErr    error
	activateErr error
	acted       []admin.Activation
}

//nolint:gosec // mot de passe fictif de test
func (f *fakeAdmin) Login(user, password string) (string, error) {
	if f.loginErr != nil || user != "admin" || password != "bon mot de passe" {
		if f.loginErr != nil {
			return "", f.loginErr
		}
		return "", admin.ErrBadCredentials
	}
	return "jeton-valide", nil
}
func (f *fakeAdmin) Logout(string) error { return nil }
func (f *fakeAdmin) Actor(token string) (string, bool) {
	return "admin", token == "jeton-valide"
}
func (f *fakeAdmin) Providers() []admin.RoleView {
	return []admin.RoleView{{Role: "llm", Active: "rules", Providers: []admin.ProviderView{{Name: "local"}}}}
}
func (f *fakeAdmin) Test(context.Context, string, string, string) (admin.TestResult, error) {
	return admin.TestResult{OK: true, Detail: "ok"}, nil
}
func (f *fakeAdmin) Activate(_ context.Context, req admin.Activation, _ string) error {
	f.acted = append(f.acted, req)
	return f.activateErr
}
func (f *fakeAdmin) Events() []admin.Event { return []admin.Event{{Actor: "admin", Action: "login"}} }

func adminRouter(f *fakeAdmin) http.Handler {
	config := Config{Administration: f}
	return NewRouter(config)
}

type adminRequest struct {
	method, path, body, cookie, origin string
}

func (r adminRequest) send(router http.Handler) *httptest.ResponseRecorder {
	request := httptest.NewRequest(r.method, "http://127.0.0.1:8080"+r.path, strings.NewReader(r.body))
	if r.method == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}
	if r.cookie != "" {
		//nolint:gosec // cookie de test, hors navigateur
		request.AddCookie(&http.Cookie{Name: adminCookie, Value: r.cookie})
	}
	if r.origin != "" {
		request.Header.Set("Origin", r.origin)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

const goodLogin = `{"username":"admin","password":"bon mot de passe"}`

// NFR-005 : rien n'est dit sans session.
func TestAdminRoutesRefuseAnonymousCalls(t *testing.T) {
	router := adminRouter(&fakeAdmin{})
	for _, r := range []adminRequest{
		{method: http.MethodGet, path: "/api/admin/providers"},
		{method: http.MethodGet, path: "/api/admin/events"},
		{method: http.MethodGet, path: "/api/admin/session"},
		{method: http.MethodPost, path: "/api/admin/providers/test", body: `{"role":"llm","name":"local"}`},
		{method: http.MethodPost, path: "/api/admin/providers/activate", body: `{"role":"llm","name":"local"}`},
		{method: http.MethodGet, path: "/api/admin/providers", cookie: "jeton-faux"},
	} {
		got := r.send(router)
		if got.Code != http.StatusUnauthorized || strings.Contains(got.Body.String(), "local") {
			t.Errorf("%s %s : %d %s", r.method, r.path, got.Code, got.Body)
		}
	}
}

func TestLoginSetsAStrictHttpOnlyCookie(t *testing.T) {
	got := adminRequest{method: http.MethodPost, path: "/api/admin/login", body: goodLogin}.send(adminRouter(&fakeAdmin{}))
	if got.Code != http.StatusOK {
		t.Fatalf("code : %d %s", got.Code, got.Body)
	}
	cookie := got.Result().Cookies()
	if len(cookie) != 1 || cookie[0].Name != adminCookie || cookie[0].Value != "jeton-valide" {
		t.Fatalf("cookies : %+v", cookie)
	}
	if !cookie[0].HttpOnly || cookie[0].SameSite != http.SameSiteStrictMode || cookie[0].Path != "/api/admin" {
		t.Fatalf("attributs : %+v", cookie[0])
	}
	if got.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control : %q", got.Header().Get("Cache-Control"))
	}
}

func TestWrongPasswordGives401WithoutCookie(t *testing.T) {
	got := adminRequest{method: http.MethodPost, path: "/api/admin/login",
		body: `{"username":"admin","password":"faux"}`}.send(adminRouter(&fakeAdmin{}))
	if got.Code != http.StatusUnauthorized || len(got.Result().Cookies()) != 0 {
		t.Fatalf("%d %v", got.Code, got.Result().Cookies())
	}
}

func TestLockedLoginGives429(t *testing.T) {
	got := adminRequest{method: http.MethodPost, path: "/api/admin/login", body: goodLogin}.
		send(adminRouter(&fakeAdmin{loginErr: admin.ErrLocked}))
	if got.Code != http.StatusTooManyRequests {
		t.Fatalf("code : %d", got.Code)
	}
}

func TestInvalidLoginBodyIsRefused(t *testing.T) {
	for _, body := range []string{``, `{}`, `{"username":"admin"}`, `{"username":"admin","password":"` + strings.Repeat("x", 100) + `"}`} {
		got := adminRequest{method: http.MethodPost, path: "/api/admin/login", body: body}.send(adminRouter(&fakeAdmin{}))
		if got.Code != http.StatusBadRequest {
			t.Errorf("%q : %d", body, got.Code)
		}
	}
}

func TestSignedInAdminSeesProvidersAndEvents(t *testing.T) {
	router := adminRouter(&fakeAdmin{})
	for _, path := range []string{"/api/admin/providers", "/api/admin/events", "/api/admin/session"} {
		got := adminRequest{method: http.MethodGet, path: path, cookie: "jeton-valide"}.send(router)
		if got.Code != http.StatusOK || got.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s : %d %s", path, got.Code, got.Body)
		}
	}
}

// FR-028 : la demande transmise est celle du corps, jamais une adresse.
func TestActivationIsForwarded(t *testing.T) {
	f := &fakeAdmin{}
	got := adminRequest{method: http.MethodPost, path: "/api/admin/providers/activate", cookie: "jeton-valide",
		body: `{"role":"llm","name":"online","acceptsExternalData":true}`}.send(adminRouter(f))
	want := admin.Activation{Role: "llm", Name: "online", AcceptsExternalData: true}
	if got.Code != http.StatusOK || len(f.acted) != 1 || f.acted[0] != want {
		t.Fatalf("%d %+v", got.Code, f.acted)
	}
}

func TestRefusalsHaveClearCodes(t *testing.T) {
	cases := map[error]struct {
		status int
		code   string
	}{
		admin.ErrNotTested:       {http.StatusConflict, "not_tested"},
		admin.ErrConsentRequired: {http.StatusConflict, "consent_required"},
		admin.ErrKeyMissing:      {http.StatusConflict, "key_missing"},
		admin.ErrUnknownProvider: {http.StatusNotFound, "unknown_provider"},
	}
	for err, want := range cases {
		got := adminRequest{method: http.MethodPost, path: "/api/admin/providers/activate", cookie: "jeton-valide",
			body: `{"role":"llm","name":"local"}`}.send(adminRouter(&fakeAdmin{activateErr: err}))
		if got.Code != want.status || !strings.Contains(got.Body.String(), want.code) {
			t.Errorf("%v : %d %s", err, got.Code, got.Body)
		}
	}
}

func TestMalformedNamesAreRefused(t *testing.T) {
	for _, body := range []string{`{"role":"llm","name":"http://evil.example"}`, `{"role":"","name":"local"}`, `{"role":"llm","name":"../x"}`} {
		got := adminRequest{method: http.MethodPost, path: "/api/admin/providers/test", cookie: "jeton-valide", body: body}.
			send(adminRouter(&fakeAdmin{}))
		if got.Code != http.StatusBadRequest {
			t.Errorf("%q : %d", body, got.Code)
		}
	}
}

// NFR-005 : un autre site ne peut pas agir au nom de l'administrateur.
func TestCrossOriginWriteIsRefused(t *testing.T) {
	f := &fakeAdmin{}
	got := adminRequest{method: http.MethodPost, path: "/api/admin/providers/activate", cookie: "jeton-valide",
		origin: "http://evil.example", body: `{"role":"llm","name":"local"}`}.send(adminRouter(f))
	if got.Code != http.StatusForbidden || len(f.acted) != 0 {
		t.Fatalf("%d %+v", got.Code, f.acted)
	}
	same := adminRequest{method: http.MethodPost, path: "/api/admin/providers/activate", cookie: "jeton-valide",
		origin: "http://127.0.0.1:8080", body: `{"role":"llm","name":"local"}`}.send(adminRouter(f))
	if same.Code != http.StatusOK {
		t.Fatalf("même origine : %d", same.Code)
	}
}

func TestLogoutClearsTheCookie(t *testing.T) {
	got := adminRequest{method: http.MethodPost, path: "/api/admin/logout", cookie: "jeton-valide", body: `{}`}.
		send(adminRouter(&fakeAdmin{}))
	cookies := got.Result().Cookies()
	if got.Code != http.StatusOK || len(cookies) != 1 || cookies[0].MaxAge >= 0 {
		t.Fatalf("%d %+v", got.Code, cookies)
	}
}

func TestAdminIsAbsentWhenNotConfigured(t *testing.T) {
	got := adminRequest{method: http.MethodPost, path: "/api/admin/login", body: goodLogin}.send(newTestRouter())
	if got.Code != http.StatusNotFound {
		t.Fatalf("code : %d", got.Code)
	}
}
