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
