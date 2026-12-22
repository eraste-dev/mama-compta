package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mamancompta/internal/admin"
)

// fakeAdmin remplace le back-office : seules les réponses de la couche web sont testées.
type fakeAdmin struct {
	loginErr error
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
	if r.method == http.MethodPost || r.body != "" {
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
	router := aiRouter(&fakeAI{})
	for _, r := range []adminRequest{
		{method: http.MethodGet, path: "/api/admin/ai"},
		{method: http.MethodGet, path: "/api/admin/events"},
		{method: http.MethodGet, path: "/api/admin/session"},
		{method: http.MethodPost, path: "/api/admin/ai/models/m1/test", body: `{}`},
		{method: http.MethodPut, path: "/api/admin/ai/actions/chat", body: `{"modelIds":[]}`},
		{method: http.MethodGet, path: "/api/admin/ai", cookie: "jeton-faux"},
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

func TestSignedInAdminSeesEventsAndSession(t *testing.T) {
	router := adminRouter(&fakeAdmin{})
	for _, path := range []string{"/api/admin/events", "/api/admin/session"} {
		got := adminRequest{method: http.MethodGet, path: path, cookie: "jeton-valide"}.send(router)
		if got.Code != http.StatusOK || got.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s : %d %s", path, got.Code, got.Body)
		}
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
