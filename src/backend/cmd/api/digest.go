package main

import (
	"cmp"
	"context"
	"log/slog"
	"os"
	"time"

	"mamancompta/internal/conversation"
	"mamancompta/internal/digest"
	"mamancompta/internal/profile"
)

// defaultDigestInterval : à chaque minute, on regarde quels bilans sont dus.
const defaultDigestInterval = time.Minute

// startDigest branche les profils et lance le planificateur du bilan du soir (FR-032).
// L'envoi est la boîte locale de la démonstration : aucun canal réel avant l'accord du pilote.
// Profils et marqueurs sont en mémoire comme les sessions : ils repartent à zéro avec le consentement.
func startDigest(engine *conversation.Engine) *digest.Mailbox {
	profiles := profile.NewMemory()
	engine.UseProfiles(profiles)
	box := digest.NewMailbox(time.Now)
	service := digest.NewService(digest.Dependencies{
		Profiles: profiles, Source: engine, Sender: box, Markers: digest.NewMemoryMarkers(), Now: time.Now,
	})
	interval := defaultDigestInterval
	if parsed, err := time.ParseDuration(cmp.Or(os.Getenv("DIGEST_INTERVAL"), "")); err == nil && parsed > 0 {
		interval = parsed
	}
	go service.Run(context.Background(), interval)
	slog.Info("bilan du soir planifié", "interval", interval.String())
	return box
}
