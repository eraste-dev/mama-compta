// Commande adminhash : fabrique le hash bcrypt du mot de passe de l'administrateur.
// Le mot de passe est lu sur l'entrée standard, jamais en argument (il resterait dans
// l'historique du terminal). À placer dans ADMIN_PASSWORD_HASH (FR-028, NFR-005).
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const (
	minLength = 12
	maxBytes  = 72 // bcrypt ignore ce qui dépasse
	cost      = 12
)

func main() {
	hash, err := hashFrom(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
	fmt.Println(hash)
}

// hashFrom lit une ligne et retourne son hash. Erreurs : entrée vide, mot de passe
// trop court ou trop long.
func hashFrom(in io.Reader) (string, error) {
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	password := strings.TrimRight(line, "\r\n")
	switch {
	case password == "":
		return "", errors.New("aucun mot de passe reçu sur l'entrée standard")
	case len([]rune(password)) < minLength:
		return "", fmt.Errorf("au moins %d caractères sont nécessaires", minLength)
	case len(password) > maxBytes:
		return "", fmt.Errorf("au plus %d octets : bcrypt ignorerait la suite", maxBytes)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	return string(hash), err
}
