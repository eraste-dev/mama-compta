package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"mamancompta/internal/activity"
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
func aiService(repo aiconfig.Repository, loaded config.Config, office *admin.Backoffice, serving serving) *aiconfig.Service {
	if repo == nil {
		repo = aiconfig.NewMemory()
		slog.Warn("configuration d'IA en mémoire : reprise du fichier à chaque démarrage")
	}
	var audit aiconfig.Auditor = discardAudit{}
	if office != nil {
		audit = auditAdapter{office.Audit()}
	}
	service := aiconfig.NewService(aiconfig.Deps{
		Repo: repo, Getenv: os.Getenv, Sealer: sealer(), Probe: probeWith(serving.observe), List: listModels, Apply: apply(serving), Audit: audit, Now: time.Now,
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

// serving regroupe ce que la mise en service d'une liste branche : le moteur, la voix, et l'observateur qui laisse
// une trace de chaque appel à un modèle (FR-044).
type serving struct {
	engine  *conversation.Engine
	voice   *speech.Switch
	observe activity.Observer
}

// meta décrit le modèle de rang rank d'une liste pour le journal d'activité : noms du back-office, jamais d'adresse ni de clé.
func meta(action activity.Action, rank int, p config.Provider) activity.Meta {
	return activity.Meta{Action: action, Provider: p.Name, Model: p.Model, Rank: rank}
}

// apply met en service la liste ordonnée d'une action : le premier fournisseur sert, les suivants prennent le relais.
// Une liste vide désactive l'action (les règles prennent le relais pour la compréhension).
func apply(s serving) aiconfig.Apply {
	return func(action aiconfig.Action, chain []config.Provider) {
		switch action {
		case aiconfig.Understanding:
			list := make([]understanding.Interpreter, 0, len(chain))
			for rank, p := range chain {
				list = append(list, s.observe.Interpreter(meta(activity.Understanding, rank, p), interpreterFor(p)))
			}
			s.engine.UseInterpreter(understanding.Fallback(list...))
		case aiconfig.Chat:
			list := make([]assistant.Assistant, 0, len(chain))
			for rank, p := range chain {
				list = append(list, s.observe.Assistant(meta(activity.Chat, rank, p), assistantFor(p)))
			}
			s.engine.UseAssistant(assistant.Fallback(list...))
		case aiconfig.Help:
			useHelp(s, chain)
		case aiconfig.Transcription:
			list := make([]speech.Transcriber, 0, len(chain))
			for rank, p := range chain {
				list = append(list, s.observe.Transcriber(meta(activity.Transcription, rank, p), transcriberFor(p)))
			}
			s.voice.Set(speech.Fallback(list...))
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
func useHelp(s serving, chain []config.Provider) {
	list := make([]knowledge.Embedder, 0, len(chain))
	for rank, p := range chain {
		list = append(list, s.observe.Embedder(meta(activity.Help, rank, p), embedderFor(p)))
	}
	index := knowledge.NewIndex(knowledge.Fallback(list...), knowledge.Articles())
	if index == nil {
		s.engine.UseHelp(nil) // un *Index nil dans l'interface ne serait pas nil
		return
	}
	s.engine.UseHelp(index)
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

// probeWith teste un modèle avec une phrase ou un silence fictifs (FR-030) et laisse la même trace qu'un vrai appel
// (action « test », rang 0) : on voit ainsi dans les logs pourquoi un test échoue (délai, réponse illisible…).
func probeWith(observe activity.Observer) aiconfig.Probe { return prober{observe}.run }

// prober porte l'observateur des tests (pattern Decorator : le test passe par les mêmes enveloppes que les vrais appels).
type prober struct{ observe activity.Observer }

func (pr prober) run(ctx context.Context, kind aiconfig.Kind, p config.Provider) error {
	at, observe := meta(activity.Test, 0, p), pr.observe
	switch kind {
	case aiconfig.KindSpeech:
		_, err := observe.Transcriber(at, transcriberFor(p)).Transcribe(ctx, speech.Audio{Data: speech.Silence(), Type: "audio/wav"})
		return err
	case aiconfig.KindText:
		found, err := observe.Interpreter(at, interpreterFor(p)).Interpret(ctx, probePhrase)
		if err != nil {
			return err
		}
		if found.Intent != understanding.Sale {
			return fmt.Errorf("%w : intention %q", errUnexpected, found.Intent)
		}
		return nil
	case aiconfig.KindEmbedding:
		vectors, err := observe.Embedder(at, embedderFor(p)).Embed(ctx, []string{probePhrase})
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
