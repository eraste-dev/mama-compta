package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticInterfaceIsServed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("simulateur"), 0o600); err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Config{StaticDir: dir})
	if got := call(router, http.MethodGet, "/", ""); got.Body.String() != "simulateur" {
		t.Fatalf("page : %d %s", got.Code, got.Body)
	}
}

func TestInvalidMerchantInJournalPath(t *testing.T) {
	got := call(newTestRouter(), http.MethodGet, "/api/merchants/A_B/journal", "")
	if got.Code != http.StatusBadRequest {
		t.Fatalf("code : %d", got.Code)
	}
}

// Réponses du serveur : l'interface ne doit pas pouvoir être encadrée, devinée ni élargie.
func TestSecurityHeadersAreSent(t *testing.T) {
	for _, path := range []string{"/health", "/api/merchants/demo-1/journal"} {
		got := call(newTestRouter(), http.MethodGet, path, "")
		for header, want := range map[string]string{
			"X-Content-Type-Options":  "nosniff",
			"X-Frame-Options":         "DENY",
			"Referrer-Policy":         "no-referrer",
			"Permissions-Policy":      "microphone=(self), camera=(), geolocation=()",
			"Content-Security-Policy": contentSecurityPolicy,
		} {
			if got.Header().Get(header) != want {
				t.Errorf("%s %s = %q ; voulu %q", path, header, got.Header().Get(header), want)
			}
		}
	}
}

// Le back-office n'est pas sur l'adresse évidente /admin.
func TestAdminPageIsNotOnObviousPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "admin.html"), []byte("bureau"), 0o600); err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Config{StaticDir: dir})
	if got := call(router, http.MethodGet, adminPagePath, ""); got.Body.String() != "bureau" {
		t.Fatalf("page : %d", got.Code)
	}
	if got := call(router, http.MethodGet, "/admin", ""); got.Code != http.StatusNotFound {
		t.Fatalf("/admin doit répondre 404, reçu %d", got.Code)
	}
}
