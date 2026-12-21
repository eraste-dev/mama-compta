package main

import (
	"crypto/rand"
	"os"
	"time"

	"mamancompta/internal/chat"
	"mamancompta/internal/config"
	"mamancompta/internal/conversation"
	"mamancompta/internal/entries"
	"mamancompta/internal/httpapi"
	"mamancompta/internal/speech"
)

// routerConfig assemble le moteur, la voix et le back-office. La voix passe par un
// Switch pour que le back-office puisse changer de fournisseur sans redémarrer.
func routerConfig(loaded config.Config) httpapi.Config {
	storage := openStorage()
	journal := entries.NewJournal(storage.entries, entries.Sources{Now: time.Now, NewID: rand.Text})
	engine := conversation.NewEngine(journal, time.Now)
	if storage.consents != nil {
		engine.UseConsents(storage.consents)
	}
	voice := &speech.Switch{}
	box := startDigest(engine, storage.profiles, storage.markers)
	queue := reviewQueue()
	engine.UseReviewer(queue)
	router := httpapi.Config{
		Engine: engine, Transcriber: voice, Now: time.Now, StaticDir: os.Getenv("STATIC_DIR"),
		Reviews: queue, Outbox: box,
	}
	// Une valeur nil typée dans l'interface passerait pour un registre actif.
	if storage.registry != nil {
		router.Registry = storage.registry
	}
	// Une valeur nil typée dans l'interface passerait pour un back-office actif.
	office := backoffice()
	observer, reader := activityTrail(storage.activity, office)
	router.Activity = reader
	ai := aiService(storage.ai, loaded, office, serving{engine: engine, voice: voice, observe: observer})
	if office != nil {
		router.Administration = office
		router.AIConfig = ai
	}
	// Idem : le service de comptes n'est branché que s'il existe.
	if storage.chats != nil {
		router.Chats = chat.NewService(storage.chats, nil)
	}
	if accounts := accountService(storage.accounts, office); accounts != nil {
		router.Accounts = accounts
	}
	return router
}
