package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"os"
	"time"

	"mamancompta/internal/chat"
	"mamancompta/internal/config"
	"mamancompta/internal/conversation"
	"mamancompta/internal/entries"
	"mamancompta/internal/httpapi"
	"mamancompta/internal/speech"
	"mamancompta/internal/understanding"
)

// probePhrase est la phrase fictive d'un test de compréhension (FR-030).
const probePhrase = "j'ai vendu du riz à 5000 francs"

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
	apply(engine, voice)(config.RoleLLM, loaded.Provider)
	apply(engine, voice)(config.RoleSTT, loaded.STT)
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
	office := backoffice(loaded, apply(engine, voice))
	if office != nil {
		router.Administration = office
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

// apply met un fournisseur en service ; nil désigne « sans IA » (FR-028).
func apply(engine *conversation.Engine, voice *speech.Switch) func(string, *config.Provider) {
	return func(role string, p *config.Provider) {
		switch {
		case role == config.RoleLLM && p == nil:
			engine.UseInterpreter(nil)
		case role == config.RoleLLM:
			engine.UseInterpreter(interpreterFor(*p))
			slog.Info("compréhension par modèle", "provider", p.Name, "model", p.Model)
		case p == nil:
			voice.Set(nil)
		default:
			voice.Set(transcriberFor(*p))
			slog.Info("transcription activée", "provider", p.Name, "model", p.Model)
		}
	}
}

func interpreterFor(p config.Provider) understanding.Interpreter {
	return understanding.NewOpenAICompatible(understanding.Settings{
		BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey, ReasoningEffort: p.ReasoningEffort,
	})
}

func transcriberFor(p config.Provider) speech.Transcriber {
	return speech.NewOpenAICompatible(speech.Settings{BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey})
}

// probe teste un fournisseur avec une phrase ou un silence fictifs (FR-030).
func probe(ctx context.Context, role string, p config.Provider) error {
	if role == config.RoleSTT {
		_, err := transcriberFor(p).Transcribe(ctx, speech.Audio{Data: speech.Silence(), Type: "audio/wav"})
		return err
	}
	found, err := interpreterFor(p).Interpret(ctx, probePhrase)
	if err != nil {
		return err
	}
	if found.Intent != understanding.Sale {
		return fmt.Errorf("%w : intention %q", errUnexpected, found.Intent)
	}
	return nil
}
