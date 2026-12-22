package secretbox

import (
	"strings"
	"testing"
)

const secret = "un-secret-de-test-long-de-plus-de-32-caracteres"

func newBox(t *testing.T, s string) *Box {
	t.Helper()
	box, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	return box
}

func TestSealThenOpenGivesTheKeyBack(t *testing.T) {
	box := newBox(t, secret)
	sealed, err := box.Seal("sk-clef-fictive-123")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := box.Open(sealed); err != nil || got != "sk-clef-fictive-123" {
		t.Fatalf("%q %v", got, err)
	}
}

// NFR-005 : la valeur conservée ne contient pas la clé en clair.
func TestTheSealedValueNeverContainsThePlainKey(t *testing.T) {
	sealed, _ := newBox(t, secret).Seal("sk-clef-fictive-123")
	if strings.Contains(sealed, "clef-fictive") {
		t.Fatalf("clé lisible : %q", sealed)
	}
}

// Deux scellés de la même clé diffèrent : rien ne dit que deux fournisseurs partagent une clé.
func TestTwoSealsOfTheSameKeyDiffer(t *testing.T) {
	box := newBox(t, secret)
	a, _ := box.Seal("k")
	b, _ := box.Seal("k")
	if a == b {
		t.Fatal("même valeur deux fois : le nonce ne change pas")
	}
}

func TestATamperedOrForeignValueIsRefused(t *testing.T) {
	box := newBox(t, secret)
	sealed, _ := box.Seal("k")
	tampered := sealed[:len(sealed)-2] + "AA"
	if _, err := box.Open(tampered); err == nil {
		t.Error("valeur modifiée acceptée")
	}
	if _, err := newBox(t, secret+"-autre").Open(sealed); err == nil {
		t.Error("ouverte avec une autre clé maître")
	}
	for _, junk := range []string{"", "v1:", "pas-base64", "v2:AAAA"} {
		if _, err := box.Open(junk); err == nil {
			t.Errorf("%q accepté", junk)
		}
	}
}

func TestAShortOrEmptySecretIsRefused(t *testing.T) {
	for _, s := range []string{"", "court", strings.Repeat("x", 31)} {
		if _, err := New(s); err == nil {
			t.Errorf("secret de %d caractères accepté", len(s))
		}
	}
}

func TestTheErrorNeverRepeatsTheSecret(t *testing.T) {
	_, err := New("court-secret")
	if err == nil || strings.Contains(err.Error(), "court-secret") {
		t.Fatalf("erreur : %v", err)
	}
}
