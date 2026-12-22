// Package secretbox chiffre les clés d'API gardées en base (FR-042, NFR-005).
//
// Le chiffrement protège la base contre une lecture seule (copie du fichier, sauvegarde perdue). Il ne protège pas
// d'un serveur entièrement compromis, qui détient aussi la clé maître : celle-ci vit dans l'environnement, jamais en base.
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

const (
	// MinSecretLength : une clé maître plus courte se devine.
	MinSecretLength = 32
	prefix          = "v1:" // version du format, pour pouvoir le faire évoluer
	info            = "maman-compta ai provider keys v1"
)

// ErrSecretTooShort : la clé maître est trop courte. Le message ne la répète pas.
var ErrSecretTooShort = errors.New("clé maître trop courte (32 caractères au moins)")

// ErrInvalid : la valeur n'est pas un scellé valide, ou elle a été modifiée, ou ce n'est pas la bonne clé maître.
var ErrInvalid = errors.New("valeur scellée invalide")

// Box scelle et ouvre des clés avec AES-256-GCM. Pattern : Adapter de crypto/cipher.
type Box struct{ aead cipher.AEAD }

// New dérive une clé AES-256 de la clé maître (HKDF-SHA256). Erreur : ErrSecretTooShort.
func New(secret string) (*Box, error) {
	if len(secret) < MinSecretLength {
		return nil, ErrSecretTooShort
	}
	key, err := hkdf.Key(sha256.New, []byte(secret), nil, info, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// Seal chiffre une clé : « v1: » puis nonce et texte chiffré en base64. Un nonce neuf à chaque appel.
func (b *Box) Seal(plain string) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(b.aead.Seal(nonce, nonce, []byte(plain), nil)), nil
}

// Open déchiffre une valeur scellée. Erreur : ErrInvalid, sans jamais citer la valeur.
func (b *Box) Open(sealed string) (string, error) {
	raw, ok := strings.CutPrefix(sealed, prefix)
	if !ok {
		return "", ErrInvalid
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || len(data) <= b.aead.NonceSize() {
		return "", ErrInvalid
	}
	nonce, body := data[:b.aead.NonceSize()], data[b.aead.NonceSize():]
	plain, err := b.aead.Open(nil, nonce, body, nil)
	if err != nil {
		return "", ErrInvalid
	}
	return string(plain), nil
}
