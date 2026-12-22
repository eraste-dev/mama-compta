// Package admin porte le back-office : connexion de l'administrateur, choix du
// fournisseur d'IA de chaque rôle, test avant activation et journal d'audit
// (FR-028, FR-030, FR-031, NFR-005). Aucune clé API n'y transite : elles restent dans
// l'environnement de l'exploitant.
package admin

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxFailures  = 5                // échecs de suite avant blocage
	lockDuration = 5 * time.Minute  // durée du blocage
	sessionIdle  = 30 * time.Minute // inactivité qui ferme la session
)

// Erreurs de connexion. Le même message sert pour un mauvais identifiant et un mauvais
// mot de passe, pour ne pas révéler lequel est juste.
var (
	ErrBadCredentials = errors.New("identifiant ou mot de passe incorrect")
	ErrLocked         = errors.New("connexion bloquée, réessayez plus tard")
)

// Authenticator vérifie le seul compte administrateur et tient les sessions en mémoire.
// Le mot de passe n'existe que haché (bcrypt) ; un redémarrage ferme toutes les sessions.
type Authenticator struct {
	mu          sync.Mutex // sérialise aussi les essais : un bruteforce ne peut pas aller plus vite
	user        string
	hash        []byte
	now         func() time.Time
	sessions    map[string]time.Time // jeton → dernier usage
	failures    int
	lockedUntil time.Time
}

// NewAuthenticator crée l'authentificateur d'un compte dont le hash bcrypt est connu.
func NewAuthenticator(user string, hash []byte, now func() time.Time) *Authenticator {
	return &Authenticator{user: user, hash: hash, now: now, sessions: map[string]time.Time{}}
}

// Login ouvre une session et retourne son jeton. Erreurs : ErrLocked, ErrBadCredentials.
// Le hash est toujours comparé, même pour un identifiant faux, pour garder le même délai.
func (a *Authenticator) Login(user, password string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if now.Before(a.lockedUntil) {
		return "", ErrLocked
	}
	userOK := subtle.ConstantTimeCompare([]byte(user), []byte(a.user)) == 1
	passwordOK := bcrypt.CompareHashAndPassword(a.hash, []byte(password)) == nil
	if !userOK || !passwordOK {
		a.failures++
		if a.failures >= maxFailures {
			a.failures, a.lockedUntil = 0, now.Add(lockDuration)
		}
		return "", ErrBadCredentials
	}
	a.failures = 0
	token := rand.Text() + rand.Text() // 256 bits
	a.sessions[token] = now
	return token, nil
}

// Actor retourne l'administrateur d'une session valide et la prolonge.
func (a *Authenticator) Actor(token string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	last, ok := a.sessions[token]
	if !ok {
		return "", false
	}
	now := a.now()
	if now.Sub(last) > sessionIdle {
		delete(a.sessions, token)
		return "", false
	}
	a.sessions[token] = now
	return a.user, true
}

// Logout ferme la session.
func (a *Authenticator) Logout(token string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.sessions, token)
}
