package account

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"

	"golang.org/x/crypto/hkdf"
)

const minSecretBytes = 32

// Keys dérive du secret unique du service trois clés indépendantes : une pour chiffrer le numéro,
// une pour son empreinte, une pour poivrer le mot de passe. Le secret vit hors base (variable
// d'environnement) : une base volée seule ne permet ni de lire les numéros ni de tester des mots de passe.
type Keys struct {
	encrypt     cipher.AEAD
	fingerprint []byte
	pepper      []byte
}

// NewKeys dérive les clés. Erreur : ErrSecretTooShort sous 32 octets.
func NewKeys(secret []byte) (*Keys, error) {
	if len(secret) < minSecretBytes {
		return nil, ErrSecretTooShort
	}
	derive := func(purpose string) ([]byte, error) {
		key := make([]byte, 32)
		_, err := io.ReadFull(hkdf.New(sha256.New, secret, nil, []byte("maman-compta/account/"+purpose)), key)
		return key, err
	}
	encryptKey, err1 := derive("phone-encrypt")
	fingerprint, err2 := derive("phone-fingerprint")
	pepper, err3 := derive("password-pepper")
	if err1 != nil || err2 != nil || err3 != nil {
		return nil, fmt.Errorf("dérivation des clés impossible")
	}
	block, err := aes.NewCipher(encryptKey)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Keys{encrypt: aead, fingerprint: fingerprint, pepper: pepper}, nil
}

// Seal chiffre une valeur (nonce aléatoire placé devant).
func (k *Keys) Seal(plain string) ([]byte, error) {
	nonce := make([]byte, k.encrypt.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return k.encrypt.Seal(nonce, nonce, []byte(plain), nil), nil
}

// Open déchiffre une valeur chiffrée par Seal. Erreur : ErrUnreadableValue (clé changée ou donnée altérée).
func (k *Keys) Open(sealed []byte) (string, error) {
	size := k.encrypt.NonceSize()
	if len(sealed) <= size {
		return "", ErrUnreadableValue
	}
	plain, err := k.encrypt.Open(nil, sealed[:size], sealed[size:], nil)
	if err != nil {
		return "", ErrUnreadableValue
	}
	return string(plain), nil
}

// Fingerprint est une empreinte à clé secrète (HMAC-SHA256) : stable, donc cherchable, mais impossible
// à rejouer sans le secret. Un « domaine » évite qu'une empreinte de numéro serve d'empreinte d'adresse.
func (k *Keys) Fingerprint(domain, value string) string {
	mac := hmac.New(sha256.New, k.fingerprint)
	mac.Write([]byte(domain + "\x00" + value))
	return hex.EncodeToString(mac.Sum(nil))
}

// PasswordDigest poivre le mot de passe avant bcrypt. Le résultat fait 44 caractères : sous la limite
// de 72 octets de bcrypt, quelle que soit la longueur du mot de passe.
func (k *Keys) PasswordDigest(password string) []byte {
	mac := hmac.New(sha256.New, k.pepper)
	mac.Write([]byte(password))
	return []byte(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
}
