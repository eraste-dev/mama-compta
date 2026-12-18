package main

import (
	"log/slog"
	"os"
	"time"

	"mamancompta/internal/account"
	"mamancompta/internal/admin"
)

// accountService active les comptes (FR-037) seulement si une base et ACCOUNT_SECRET existent.
// Le secret (32 caractères au moins) chiffre les numéros et poivre les mots de passe : il vit hors du
// dépôt et hors de la base. Le perdre rend les numéros illisibles ; le changer invalide les mots de passe.
// Un secret trop court arrête le démarrage plutôt que de protéger mal.
func accountService(repo account.Repository, office *admin.Backoffice) *account.Service {
	secret := os.Getenv("ACCOUNT_SECRET")
	switch {
	case repo == nil:
		slog.Info("comptes désactivés : il faut une base (DATABASE_PATH)")
		return nil
	case secret == "":
		slog.Info("comptes désactivés : ACCOUNT_SECRET absent")
		return nil
	}
	deps := account.Deps{Repo: repo, Secret: []byte(secret), Now: time.Now}
	if office != nil {
		deps.Audit = office
	}
	service, err := account.NewService(deps)
	if err != nil {
		fatal("secret des comptes", err)
	}
	slog.Info("comptes activés")
	return service
}
