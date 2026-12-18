package admin

import (
	"context"
	"errors"
)

// unknownActor remplace l'identifiant saisi lors d'un échec : il pourrait être un mot de
// passe tapé au mauvais endroit.
const unknownActor = "inconnu"

// Backoffice est la façade de l'administration : connexion, réglages et journal.
// Elle est ce que la couche web connaît (pattern Facade).
type Backoffice struct {
	auth    *Authenticator
	service *Service
	audit   *Audit
}

// NewBackoffice assemble la façade.
func NewBackoffice(auth *Authenticator, service *Service, audit *Audit) *Backoffice {
	return &Backoffice{auth: auth, service: service, audit: audit}
}

// Login ouvre une session et journalise l'essai (FR-031). Si le journal est
// indisponible, la connexion est refusée : pas d'accès sans trace.
func (b *Backoffice) Login(user, password string) (string, error) {
	token, err := b.auth.Login(user, password)
	event := Event{At: b.auth.now(), Actor: unknownActor, Action: "login", Result: "failed"}
	switch {
	case err == nil:
		event.Actor, event.Result = user, "ok"
	case errors.Is(err, ErrLocked):
		event.Result, event.Detail = "refused", "locked"
	}
	if recordErr := b.audit.Record(event); recordErr != nil {
		if err == nil {
			b.auth.Logout(token)
		}
		return "", errors.Join(errors.New("journal d'audit indisponible"), recordErr)
	}
	return token, err
}

// Logout ferme la session et le journalise. L'erreur du journal est retournée.
func (b *Backoffice) Logout(token string) error {
	who, ok := b.auth.Actor(token)
	b.auth.Logout(token)
	if !ok {
		return nil
	}
	return b.audit.Record(Event{At: b.auth.now(), Actor: who, Action: "logout", Result: "ok"})
}

// Actor retourne l'administrateur d'une session valide.
func (b *Backoffice) Actor(token string) (string, bool) { return b.auth.Actor(token) }

// Providers décrit les fournisseurs par rôle.
func (b *Backoffice) Providers() []RoleView { return b.service.Providers() }

// Test essaie un fournisseur (FR-030).
func (b *Backoffice) Test(ctx context.Context, role, name, actor string) (TestResult, error) {
	return b.service.Test(ctx, role, name, actor)
}

// Activate met un fournisseur en service (FR-028).
func (b *Backoffice) Activate(ctx context.Context, req Activation, actor string) error {
	return b.service.Activate(ctx, req, actor)
}

// Events retourne le journal d'audit, du plus récent au plus ancien (FR-031).
func (b *Backoffice) Events() []Event {
	events := b.audit.List()
	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}
	return events
}

// Note journalise une action de l'administrateur qui n'a ni fournisseur ni texte à garder, comme le
// blocage d'un compte (FR-031, FR-038). Le détail est un code court : jamais un numéro ni un identifiant.
func (b *Backoffice) Note(actor, action string) error {
	return b.audit.Record(Event{At: b.auth.now(), Actor: actor, Action: action, Result: "ok", Detail: "account"})
}
