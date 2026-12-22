package admin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sampleEvent(action string) Event {
	return Event{At: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC), Actor: "admin", Action: action,
		Role: "llm", From: "local", To: "online", Result: "ok"}
}

// FR-031 : le journal garde l'ordre et survit au redémarrage.
func TestAuditKeepsEventsAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	first, err := OpenAudit(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"login", "test", "activate"} {
		if err := first.Record(sampleEvent(a)); err != nil {
			t.Fatal(err)
		}
	}
	reopened, err := OpenAudit(path)
	if err != nil {
		t.Fatal(err)
	}
	got := reopened.List()
	if len(got) != 3 || got[0].Action != "login" || got[2].Action != "activate" {
		t.Fatalf("journal : %+v", got)
	}
}

func TestAuditWithoutPathStaysInMemory(t *testing.T) {
	audit, err := OpenAudit("")
	if err != nil {
		t.Fatal(err)
	}
	_ = audit.Record(sampleEvent("login"))
	if len(audit.List()) != 1 {
		t.Fatal("l'événement aurait dû être gardé")
	}
}

func TestAuditRefusesACorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	if err := os.WriteFile(path, []byte("pas du json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenAudit(path); err == nil {
		t.Fatal("un journal d'audit abîmé doit arrêter le démarrage")
	}
}

func TestAuditFileIsPrivateAndHasNoSecretField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	audit, _ := OpenAudit(path)
	_ = audit.Record(sampleEvent("login"))
	info, _ := os.Stat(path)
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("droits trop larges : %v", info.Mode().Perm())
	}
	data, _ := os.ReadFile(path) //nolint:gosec // chemin de test
	for _, forbidden := range []string{"password", "key", "text", "phrase"} {
		if strings.Contains(strings.ToLower(string(data)), forbidden) {
			t.Fatalf("le journal ne doit pas contenir %q : %s", forbidden, data)
		}
	}
}

func TestListReturnsACopy(t *testing.T) {
	audit, _ := OpenAudit("")
	_ = audit.Record(sampleEvent("login"))
	audit.List()[0].Actor = "intrus"
	if audit.List()[0].Actor != "admin" {
		t.Fatal("la liste retournée ne doit pas modifier le journal")
	}
}
