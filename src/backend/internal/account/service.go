package account

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	minPassword     = 8
	maxPassword     = 128
	hashCost        = 12
	window          = 15 * time.Minute
	phoneFailures   = 5  // échecs tolérés par numéro dans la fenêtre
	sourceFailures  = 20 // échecs tolérés par adresse : plus large, des foyers partagent une adresse
	registrations   = 10 // créations tolérées par adresse dans la fenêtre
	domainPhone     = "phone"
	domainSource    = "source"
	domainRef       = "ref"
	attemptLogin    = "login:"
	attemptRegister = "register:"
)

// Deps regroupe ce dont le service a besoin.
type Deps struct {
	Repo   Repository
	Secret []byte
	Now    func() time.Time
	Audit  Audit // facultatif : sans lui, les blocages ne sont pas journalisés
	Cost   int   // coût de bcrypt ; 0 : valeur de production, un test peut le baisser
}

// Service crée les comptes, connecte et administre.
//
// Pattern : Facade sur le dépôt, les clés et la limitation des essais.
type Service struct {
	repo  Repository
	keys  *Keys
	now   func() time.Time
	audit Audit
	cost  int
	dummy []byte // empreinte jetable : la connexion d'un numéro inconnu coûte autant de temps qu'un vrai
}

// NewService construit le service. Erreur : secret trop court.
func NewService(deps Deps) (*Service, error) {
	keys, err := NewKeys(deps.Secret)
	if err != nil {
		return nil, err
	}
	cost := deps.Cost
	if cost == 0 {
		cost = hashCost
	}
	dummy, err := bcrypt.GenerateFromPassword(keys.PasswordDigest("jetable"), cost)
	if err != nil {
		return nil, err
	}
	return &Service{repo: deps.Repo, keys: keys, now: deps.Now, audit: deps.Audit, cost: cost, dummy: dummy}, nil
}

// Register crée le compte d'une commerçante déjà connue (FR-037).
// Erreurs : ErrLocked (trop de créations depuis cette adresse), ErrInvalidPhone, ErrWeakPassword,
// ErrTaken, ErrHasAccount.
func (s *Service) Register(ctx context.Context, req Registration) error {
	source := s.keys.Fingerprint(domainSource, req.Source)
	if err := s.guard(ctx, attemptRegister+source, registrations); err != nil {
		return err
	}
	if err := s.repo.AddAttempt(ctx, attemptRegister+source, s.now()); err != nil {
		return err
	}
	phone, err := Normalize(req.Phone)
	if err != nil {
		return err
	}
	if err := checkPassword(req.Password, phone); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword(s.keys.PasswordDigest(req.Password), s.cost)
	if err != nil {
		return err
	}
	sealed, err := s.keys.Seal(phone)
	if err != nil {
		return err
	}
	return s.repo.Create(ctx, Record{
		MerchantID: req.MerchantID, PhoneCipher: sealed, PasswordHash: string(hash),
		PhoneHash: s.keys.Fingerprint(domainPhone, phone), CreatedAt: s.now().UTC(),
	})
}

// Login vérifie le numéro et le mot de passe et retourne l'identifiant de la commerçante (FR-037).
// Un numéro inconnu, un numéro mal formé et un mauvais mot de passe donnent la même erreur,
// après le même travail : rien n'indique si un numéro a un compte.
// Erreurs : ErrBadCredentials, ErrLocked, ErrBlocked.
func (s *Service) Login(ctx context.Context, req Credentials) (string, error) {
	source := attemptLogin + s.keys.Fingerprint(domainSource, req.Source)
	phone, phoneErr := Normalize(req.Phone)
	phoneKey := attemptLogin + s.keys.Fingerprint(domainPhone, phone)
	if err := errors.Join(s.guard(ctx, phoneKey, phoneFailures), s.guard(ctx, source, sourceFailures)); err != nil {
		return "", ErrLocked
	}
	record, lookupErr := s.repo.ByPhone(ctx, s.keys.Fingerprint(domainPhone, phone))
	hash := s.dummy
	if lookupErr == nil {
		hash = []byte(record.PasswordHash)
	}
	matched := bcrypt.CompareHashAndPassword(hash, s.keys.PasswordDigest(req.Password)) == nil
	if phoneErr != nil || lookupErr != nil || !matched {
		now := s.now()
		return "", errors.Join(ErrBadCredentials, s.repo.AddAttempt(ctx, phoneKey, now), s.repo.AddAttempt(ctx, source, now))
	}
	if record.Blocked {
		return "", ErrBlocked
	}
	return record.MerchantID, nil
}

// guard refuse si la clé a déjà atteint sa limite dans la fenêtre.
func (s *Service) guard(ctx context.Context, key string, limit int) error {
	count, err := s.repo.CountAttempts(ctx, key, s.now().Add(-window))
	if err != nil {
		return err
	}
	if count >= limit {
		return ErrLocked
	}
	return nil
}

// checkPassword applique la règle de mot de passe : 8 caractères au moins, et pas le numéro lui-même.
func checkPassword(password, phone string) error {
	length := utf8.RuneCountInString(password)
	if length < minPassword || length > maxPassword || password == phone || password == phone[len("+"+countryCode):] {
		return ErrWeakPassword
	}
	return nil
}
