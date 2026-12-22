package compbench

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeAPI imite l'API : une commerçante neuve, le consentement, puis la réponse choisie.
func fakeAPI(t *testing.T, reply string) (*httptest.Server, *[]string) {
	t.Helper()
	var mu sync.Mutex
	hosts := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hosts = append(hosts, r.Host)
		mu.Unlock()
		if r.URL.Path == "/api/merchants" {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"merchantId":"neuve-1"}`))
			return
		}
		var body struct{ Text string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Text == "vendu" {
			_, _ = w.Write([]byte(reply))
			return
		}
		_, _ = w.Write([]byte(`{"reply":"ok","expects":"","proposal":null}`))
	}))
	t.Cleanup(server.Close)
	return server, &hosts
}

func TestHTTPSubjectReadsTheProposalAndNeverConfirms(t *testing.T) {
	server, _ := fakeAPI(t, `{"reply":"Vente de 3 000 francs. C'est bien ça ?","expects":"yes_no","proposal":{"kind":"sale","amount":3000}}`)
	got, err := NewHTTPSubject(server.URL).Understand(context.Background(), "vendu")
	if err != nil || got.Intent != Sale || got.Amount != 3000 || got.Elapsed <= 0 {
		t.Fatalf("observé : %+v, %v", got, err)
	}
}

func TestHTTPSubjectPresentsTheLocalHostName(t *testing.T) {
	server, hosts := fakeAPI(t, `{"reply":"Je n'ai pas bien compris, pouvez-vous répéter ?","expects":"","proposal":null}`)
	if _, err := NewHTTPSubject(server.URL).Understand(context.Background(), "vendu"); err != nil {
		t.Fatal(err)
	}
	for _, host := range *hosts {
		if host != "localhost" {
			t.Fatalf("nom présenté : %q", host)
		}
	}
}

func TestHTTPSubjectReportsARefusedOrUnreachableAPI(t *testing.T) {
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer refusing.Close()
	if _, err := NewHTTPSubject(refusing.URL).Understand(context.Background(), "vendu"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("erreur : %v", err)
	}
	if _, err := NewHTTPSubject("http://127.0.0.1:1").Understand(context.Background(), "vendu"); err == nil {
		t.Fatal("une API absente doit être signalée")
	}
}
