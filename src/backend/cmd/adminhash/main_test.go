package main

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashAcceptsALongPasswordAndVerifies(t *testing.T) {
	hash, err := hashFrom(strings.NewReader("un mot de passe assez long\n"))
	if err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte("un mot de passe assez long")) != nil {
		t.Fatal("le hash ne correspond pas au mot de passe saisi")
	}
}

func TestHashRefusesAShortPassword(t *testing.T) {
	if _, err := hashFrom(strings.NewReader("court\n")); err == nil {
		t.Fatal("un mot de passe de moins de 12 caractères doit être refusé")
	}
}

func TestHashRefusesAnEmptyInput(t *testing.T) {
	if _, err := hashFrom(strings.NewReader("")); err == nil {
		t.Fatal("une entrée vide doit être refusée")
	}
}

func TestHashRefusesAPasswordBeyondBcryptLimit(t *testing.T) {
	if _, err := hashFrom(strings.NewReader(strings.Repeat("x", 73) + "\n")); err == nil {
		t.Fatal("bcrypt ignore tout après 72 octets : il faut refuser")
	}
}
