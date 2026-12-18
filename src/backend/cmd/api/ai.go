package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"mamancompta/internal/admin"
	"mamancompta/internal/aiconfig"
	"mamancompta/internal/assistant"
	"mamancompta/internal/config"
	"mamancompta/internal/conversation"
	"mamancompta/internal/knowledge"
	"mamancompta/internal/secretbox"
	"mamancompta/internal/speech"
	"mamancompta/internal/understanding"
)

// probePhrase est la phrase fictive d'un test de compréhension (FR-030).
const probePhrase = "j'ai vendu du riz à 5000 francs"

// aiService assemble la configuration des fournisseurs d'IA (FR-042, FR-043) : base (ou mémoire), reprise du fichier
// au premier démarrage, puis mise en service de la liste de chaque action. Elle tourne même sans back-office : c'est
// elle qui branche la compréhension et la voix.
func aiService(repo aiconfig.Repository, loaded config.Config, office *admin.Backoffice,
	engine *conversation.Engine, voice *speech.Switch) *aiconfig.Service {
	if repo == nil {
		repo = aiconfig.NewMemory()
		slog.Warn("configuration d'IA en mémoire : reprise du fichier à chaque démarrage")
	}
	var audit aiconfig.Auditor = discardAudit{}
	if office != nil {
		audit = auditAdapter{office.Audit()}
	}
	service := aiconfig.NewService(aiconfig.Deps{
		Repo: repo, Getenv: os.Getenv, Sealer: sealer(), Probe: probe, List: listModels, Apply: apply(engine, voice), Audit: audit, Now: time.Now,
	})
	ctx := context.Background()
	if err := service.Seed(ctx, loaded); err != nil {
		fatal("configuration d'IA", err)
	}
	if err := service.Start(ctx); err != nil {
		fatal("configuration d'IA", err)
	}
	return service
}

// sealer prépare le chiffrement des clés saisies (FR-042). Sans AI_KEY_SECRET, la saisie est désactivée ; avec une clé
// maître trop courte, le serveur refuse de démarrer plutôt que de chiffrer mal. Le message ne répète jamais la clé maître.
func sealer() aiconfig.Sealer {
	secret := os.Getenv("AI_KEY_SECRET")
	if secret == "" {
		slog.Info("saisie des clés d'API désactivée : AI_KEY_SECRET absent")
		return nil
	}
	box, err := secretbox.New(secret)
	if err != nil {
		fatal("AI_KEY_SECRET", err)
	}
	return box
}

// auditAdapter écrit les événements de configuration dans le journal d'audit du back-office (FR-031).
type auditAdapter struct{ audit *admin.Audit }

func (a auditAdapter) Record(e aiconfig.Event) error {
	return a.audit.Record(admin.Event{At: e.At, Actor: e.Actor, Action: e.Action, Role: e.Target, Result: e.Result, Detail: e.Detail})
}

// discardAudit sert quand le back-office est désactivé : personne ne peut alors modifier la configuration.
type discardAudit struct{}

func (discardAudit) Record(aiconfig.Event) error { return nil }

// apply met en service la liste ordonnée d'une action : le premier fournisseur sert, les suivants prennent le relais.
// Une liste vide désactive l'action (les règles prennent le relais pour la compréhension).
func apply(engine *conversation.Engine, voice *speech.Switch) aiconfig.Apply {
	return func(action aiconfig.Action, chain []config.Provider) {
		switch action {
		case aiconfig.Understanding:
			list := make([]understanding.Interpreter, 0, len(chain))
			for _, p := range chain {
				list = append(list, interpreterFor(p))
			}
			engine.UseInterpreter(understanding.Fallback(list...))
		case aiconfig.Chat:
			list := make([]assistant.Assistant, 0, len(chain))
			for _, p := range chain {
				list = append(list, assistantFor(p))
			}
			engine.UseAssistant(assistant.Fallback(list...))
		case aiconfig.Help:
			useHelp(engine, chain)
		case aiconfig.Transcription:
			list := make([]speech.Transcriber, 0, len(chain))
			for _, p := range chain {
				list = append(list, transcriberFor(p))
			}
			voice.Set(speech.Fallback(list...))
		default:
			slog.Info("liste enregistrée, action pas encore branchée", "action", action, "modeles", len(chain))
			return
		}
		slog.Info("fournisseurs en service", "action", action, "modeles", len(chain))
	}
}

func interpreterFor(p config.Provider) understanding.Interpreter {
	return understanding.NewOpenAICompatible(understanding.Settings{
		BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey, ReasoningEffort: p.ReasoningEffort,
	})
}

// useHelp met en service la base d'aide : un nouvel index par liste, car les vecteurs de deux modèles ne se comparent
// pas. Liste vide : l'assistant répond sans textes d'aide.
func useHelp(engine *conversation.Engine, chain []config.Provider) {
	list := make([]knowledge.Embedder, 0, len(chain))
	for _, p := range chain {
		list = append(list, embedderFor(p))
	}
	index := knowledge.NewIndex(knowledge.Fallback(list...), knowledge.Articles())
	if index == nil {
		engine.UseHelp(nil) // un *Index nil dans l'interface ne serait pas nil
		return
	}
	engine.UseHelp(index)
}

func embedderFor(p config.Provider) knowledge.Embedder {
	return knowledge.NewOpenAICompatible(knowledge.Settings{BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey})
}

func assistantFor(p config.Provider) assistant.Assistant {
	return assistant.NewOpenAICompatible(assistant.Settings{
		BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey, ReasoningEffort: p.ReasoningEffort,
	})
}

func transcriberFor(p config.Provider) speech.Transcriber {
	return speech.NewOpenAICompatible(speech.Settings{BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey})
}

// probe teste un modèle avec une phrase ou un silence fictifs (FR-030).
func probe(ctx context.Context, kind aiconfig.Kind, p config.Provider) error {
	switch kind {
	case aiconfig.KindSpeech:
		_, err := transcriberFor(p).Transcribe(ctx, speech.Audio{Data: speech.Silence(), Type: "audio/wav"})
		return err
	case aiconfig.KindText:
		found, err := interpreterFor(p).Interpret(ctx, probePhrase)
		if err != nil {
			return err
		}
		if found.Intent != understanding.Sale {
			return fmt.Errorf("%w : intention %q", errUnexpected, found.Intent)
		}
		return nil
	case aiconfig.KindEmbedding:
		vectors, err := embedderFor(p).Embed(ctx, []string{probePhrase})
		if err != nil {
			return err
		}
		if len(vectors) != 1 || len(vectors[0]) == 0 {
			return errUnexpected
		}
		return nil
	}
	return aiconfig.ErrNoProbe
}
