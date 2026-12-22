package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// say fait écrire une opération confirmée par la commerçante, comme dans l'interface.
func say(t *testing.T, router http.Handler, merchant string, texts ...string) {
	t.Helper()
	for i, text := range append([]string{"bonjour", "oui"}, texts...) {
		body := `{"merchantId":"` + merchant + `","messageId":"r` + strconv.Itoa(i) + `","text":"` + text + `"}`
		if got := call(router, http.MethodPost, "/api/messages", body); got.Code != 200 {
			t.Fatalf("message %q : %d", text, got.Code)
		}
	}
}

// FR-040 : le rapport donne les chiffres et le détail par produit.
func TestReportGivesFiguresAndProducts(t *testing.T) {
	router := newTestRouter()
	say(t, router, "demo-1", "j'ai vendu pour 75 000 de riz", "oui", "j'ai acheté pour 60 000 de riz", "oui")
	got := call(router, http.MethodGet, "/api/merchants/demo-1/report?period=month", "")
	body := got.Body.String()
	if got.Code != 200 || !strings.Contains(body, `"sales":75000`) || !strings.Contains(body, `"margin":15000`) ||
		!strings.Contains(body, `"observations":[`) {
		t.Fatalf("rapport %d %s", got.Code, body)
	}
}

func TestReportRefusesAnUnknownPeriod(t *testing.T) {
	if got := call(newTestRouter(), http.MethodGet, "/api/merchants/demo-1/report?period=year", ""); got.Code != http.StatusBadRequest {
		t.Fatalf("code %d", got.Code)
	}
}

// FR-022 : l'export est un fichier à télécharger, sans identifiant, que le serveur n'enregistre pas.
func TestCSVExportIsADownloadWithoutIdentifiers(t *testing.T) {
	router := newTestRouter()
	say(t, router, "demo-1", "j'ai vendu pour 75 000 de riz", "oui")
	got := call(router, http.MethodGet, "/api/merchants/demo-1/export.csv?period=month", "")
	if got.Code != 200 || !strings.HasPrefix(got.Header().Get("Content-Type"), "text/csv") ||
		!strings.Contains(got.Header().Get("Content-Disposition"), "attachment") || got.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("en-têtes %d %v", got.Code, got.Header())
	}
	if body := got.Body.String(); !strings.Contains(body, ";75000;") || strings.Contains(body, "demo-1") {
		t.Fatalf("csv %q", body)
	}
}

// NFR-005 : un journal inconnu répond comme n'importe quel journal inexistant.
func TestExportOfAnUnknownMerchantLooksNonexistent(t *testing.T) {
	config := newTestConfig()
	config.Registry = &fakeRegistry{issued: map[string]bool{"m1": true}}
	router := NewRouter(config)
	a := call(router, http.MethodGet, "/api/merchants/m2/export.csv", "")
	b := call(router, http.MethodGet, "/api/merchants/m3/export.csv", "")
	if a.Code != http.StatusNotFound || a.Body.String() != b.Body.String() {
		t.Fatalf("%d %q / %d %q", a.Code, a.Body.String(), b.Code, b.Body.String())
	}
}

// FR-022 : le PDF est un téléchargement qui porte la mention « non audité » et aucun identifiant.
func TestPDFExportIsADownloadWithTheUnauditedNotice(t *testing.T) {
	router := newTestRouter()
	say(t, router, "demo-1", "j'ai vendu pour 75 000 de riz", "oui")
	got := call(router, http.MethodGet, "/api/merchants/demo-1/export.pdf?period=month", "")
	body := got.Body.String()
	if got.Code != 200 || got.Header().Get("Content-Type") != "application/pdf" ||
		!strings.Contains(got.Header().Get("Content-Disposition"), "attachment") || got.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("en-têtes %d %v", got.Code, got.Header())
	}
	if !strings.HasPrefix(body, "%PDF-") || !strings.Contains(body, "75 000 F") || !strings.Contains(body, "non aud") || strings.Contains(body, "demo-1") {
		t.Fatal("contenu du PDF inattendu")
	}
}

func TestPDFExportOfAnUnknownMerchantLooksNonexistent(t *testing.T) {
	config := newTestConfig()
	config.Registry = &fakeRegistry{issued: map[string]bool{"m1": true}}
	router := NewRouter(config)
	a := call(router, http.MethodGet, "/api/merchants/m2/export.pdf", "")
	b := call(router, http.MethodGet, "/api/merchants/m3/export.pdf", "")
	if a.Code != http.StatusNotFound || a.Body.String() != b.Body.String() {
		t.Fatalf("%d / %d", a.Code, b.Code)
	}
}
