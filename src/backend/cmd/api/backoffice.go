package main

import (
	"cmp"
	"log/slog"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"

	"mamancompta/internal/admin"
	"mamancompta/internal/config"
)

var errUnexpected = admin.ErrUnexpected

// backoffice active l'administration seulement si ADMIN_PASSWORD_HASH est fourni (hash
// bcrypt, jamais le mot de passe). Sans lui, aucune adresse /api/admin n'existe.
// Variables : ADMIN_USER, ADMIN_PASSWORD_HASH, SETTINGS_PATH, AUDIT_PATH.
func backoffice(loaded config.Config, apply admin.Apply) *admin.Backoffice {
	hash := os.Getenv("ADMIN_PASSWORD_HASH")
	if hash == "" {
		slog.Info("back-office désactivé : ADMIN_PASSWORD_HASH absent")
		return nil
	}
	if _, err := bcrypt.Cost([]byte(hash)); err != nil {
		fatal("ADMIN_PASSWORD_HASH n'est pas un hash bcrypt", err)
	}
	audit, err := admin.OpenAudit(os.Getenv("AUDIT_PATH"))
	if err != nil {
		fatal("journal d'audit", err)
	}
	service, err := admin.NewService(admin.Deps{
		Config: loaded, SettingsPath: os.Getenv("SETTINGS_PATH"), Audit: audit,
		Probe: probe, Apply: apply, Now: time.Now,
	})
	if err != nil {
		fatal("réglages", err)
	}
	user := cmp.Or(os.Getenv("ADMIN_USER"), "admin")
	slog.Info("back-office activé")
	return admin.NewBackoffice(admin.NewAuthenticator(user, []byte(hash), time.Now), service, audit)
}

func fatal(what string, err error) {
	slog.Error("démarrage impossible", "what", what, "error", err)
	os.Exit(1)
}
