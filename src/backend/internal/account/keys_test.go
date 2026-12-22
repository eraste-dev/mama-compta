package account

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

var testSecret = []byte(strings.Repeat("s", 40))

func TestKeysRefuseAShortSecret(t *testing.T) {
	if _, err := NewKeys([]byte("court")); !errors.Is(err, ErrSecretTooShort) {
		t.Fatalf("erreur : %v", err)
	}
}

func TestSealThenOpenGivesTheValueBack(t *testing.T) {
	keys, _ := NewKeys(testSecret)
	sealed, err := keys.Seal("+2250700000001")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("0700000001")) {
		t.Fatal("le numéro apparaît en clair")
	}
	if got, err := keys.Open(sealed); err != nil || got != "+2250700000001" {
		t.Fatalf("relu : %q, %v", got, err)
	}
}

func TestOpenRefusesATamperedOrForeignValue(t *testing.T) {
	keys, _ := NewKeys(testSecret)
	other, _ := NewKeys([]byte(strings.Repeat("t", 40)))
	sealed, _ := keys.Seal("x")
	if _, err := other.Open(sealed); !errors.Is(err, ErrUnreadableValue) {
		t.Fatalf("autre clé : %v", err)
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := keys.Open(sealed); !errors.Is(err, ErrUnreadableValue) {
		t.Fatalf("valeur altérée : %v", err)
	}
	if _, err := keys.Open([]byte("trop court")); !errors.Is(err, ErrUnreadableValue) {
		t.Fatalf("valeur courte : %v", err)
	}
}

func TestFingerprintIsStableAndSeparatedByDomain(t *testing.T) {
	keys, _ := NewKeys(testSecret)
	if keys.Fingerprint("phone", "a") != keys.Fingerprint("phone", "a") {
		t.Fatal("l'empreinte doit être stable")
	}
	if keys.Fingerprint("phone", "a") == keys.Fingerprint("source", "a") {
		t.Fatal("deux domaines ne doivent pas se confondre")
	}
}

func TestPasswordDigestFitsUnderBcryptLimit(t *testing.T) {
	keys, _ := NewKeys(testSecret)
	if n := len(keys.PasswordDigest(strings.Repeat("é", 128))); n > 72 {
		t.Fatalf("empreinte de %d octets", n)
	}
}
