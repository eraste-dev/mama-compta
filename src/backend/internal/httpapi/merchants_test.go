package httpapi

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// fakeRegistry ne reconnaît que les identifiants qu'il a délivrés.
type fakeRegistry struct{ issued map[string]bool }

func (f *fakeRegistry) Issue(context.Context) (string, error) {
	id := "issued-" + strconv.Itoa(len(f.issued)+1)
	f.issued[id] = true
	return id, nil
}

func (f *fakeRegistry) Exists(_ context.Context, id string) (bool, error) { return f.issued[id], nil }

// ADR-006 : sans compte, l'identifiant délivré est aléatoire et accepté par l'API.
func TestAMerchantIDIsIssuedWithoutAccount(t *testing.T) {
	response := call(newTestRouter(), http.MethodPost, "/api/merchants", "{}")

	if response.Code != http.StatusCreated {
		t.Fatalf("code : %d", response.Code)
	}
	if !regexp.MustCompile(`"merchantId":"[a-z0-9-]{1,32}"`).MatchString(response.Body.String()) {
		t.Fatalf("corps : %s", response.Body)
	}
}

func TestTwoIssuedIDsAreDifferent(t *testing.T) {
	router := newTestRouter()
	first := call(router, http.MethodPost, "/api/merchants", "{}").Body.String()
	second := call(router, http.MethodPost, "/api/merchants", "{}").Body.String()
	if first == second {
		t.Fatalf("deux identifiants identiques : %s", first)
	}
}

// Avec un registre, un identifiant jamais délivré n'ouvre rien : ni message, ni journal, ni boîte.
func TestAnUnknownMerchantIsRefusedEverywhere(t *testing.T) {
	config := newTestConfig()
	config.Registry = &fakeRegistry{issued: map[string]bool{}}
	router := NewRouter(config)
	message := `{"merchantId":"devine-1","messageId":"m1","text":"bonjour"}`

	if code := call(router, http.MethodPost, "/api/messages", message).Code; code != http.StatusNotFound {
		t.Errorf("message : %d", code)
	}
	if code := call(router, http.MethodGet, "/api/merchants/devine-1/journal", "").Code; code != http.StatusNotFound {
		t.Errorf("journal : %d", code)
	}
}

func TestAnIssuedMerchantCanTalk(t *testing.T) {
	config := newTestConfig()
	config.Registry = &fakeRegistry{issued: map[string]bool{}}
	router := NewRouter(config)
	created := call(router, http.MethodPost, "/api/merchants", "{}").Body.String()
	id := strings.Split(strings.Split(created, `"merchantId":"`)[1], `"`)[0]

	response := call(router, http.MethodPost, "/api/messages",
		`{"merchantId":"`+id+`","messageId":"m1","text":"bonjour"}`)

	if response.Code != http.StatusOK {
		t.Fatalf("code : %d %s", response.Code, response.Body)
	}
}
