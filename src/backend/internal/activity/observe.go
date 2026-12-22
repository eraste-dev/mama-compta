package activity

import (
	"context"
	"regexp"
	"time"

	"mamancompta/internal/assistant"
	"mamancompta/internal/knowledge"
	"mamancompta/internal/speech"
	"mamancompta/internal/understanding"
)

// Sink reçoit les traces ; *Recorder en est l'implémentation. Port côté consommateur.
type Sink interface{ Record(Event) }

// Meta dit qui est appelé : l'action, le fournisseur et le modèle tels que le back-office les nomme, et le rang
// dans la liste de l'action.
type Meta struct {
	Action   Action
	Provider string
	Model    string
	Rank     int
}

// Observer enveloppe les modèles pour laisser une trace de chaque appel (FR-044).
// Le contenu de l'appel (phrase, réponse, audio) ne lui est jamais montré aux fins de trace : il ne lit que la durée,
// l'erreur et, pour une compréhension, le code d'intention.
//
// Pattern : Decorator.
type Observer struct {
	Sink Sink
	Now  func() time.Time
}

const maxName = 64

var intentCode = regexp.MustCompile(`^[a-z_]{1,32}$`)

// Interpreter enveloppe un modèle de compréhension. Sans Sink, il est rendu tel quel.
func (o Observer) Interpreter(meta Meta, next understanding.Interpreter) understanding.Interpreter {
	if o.Sink == nil {
		return next
	}
	return observedInterpreter{o, meta, next}
}

// Assistant enveloppe un modèle de conversation.
func (o Observer) Assistant(meta Meta, next assistant.Assistant) assistant.Assistant {
	if o.Sink == nil {
		return next
	}
	return observedAssistant{o, meta, next}
}

// Embedder enveloppe un modèle de vecteurs.
func (o Observer) Embedder(meta Meta, next knowledge.Embedder) knowledge.Embedder {
	if o.Sink == nil {
		return next
	}
	return observedEmbedder{o, meta, next}
}

// Transcriber enveloppe un modèle de transcription.
func (o Observer) Transcriber(meta Meta, next speech.Transcriber) speech.Transcriber {
	if o.Sink == nil {
		return next
	}
	return observedTranscriber{o, meta, next}
}

// record range la trace d'un appel qui vient de finir.
func (o Observer) record(meta Meta, started time.Time, err, badFormat error, intent string) {
	event := Event{
		At: started.UTC(), Action: meta.Action, Provider: clip(meta.Provider), Model: clip(meta.Model),
		Rank: meta.Rank, DurationMs: o.Now().Sub(started).Milliseconds(), Result: Classify(err, badFormat),
	}
	if event.Result == OK && intentCode.MatchString(intent) {
		event.Intent = intent
	}
	o.Sink.Record(event)
}

func clip(name string) string {
	if runes := []rune(name); len(runes) > maxName {
		return string(runes[:maxName])
	}
	return name
}

type observedInterpreter struct {
	Observer
	meta Meta
	next understanding.Interpreter
}

func (o observedInterpreter) Interpret(ctx context.Context, text string) (understanding.Interpretation, error) {
	started := o.Now()
	found, err := o.next.Interpret(ctx, text)
	o.record(o.meta, started, err, understanding.ErrFormat, string(found.Intent))
	return found, err
}

type observedAssistant struct {
	Observer
	meta Meta
	next assistant.Assistant
}

func (o observedAssistant) Reply(ctx context.Context, request assistant.Request) (string, error) {
	started := o.Now()
	answer, err := o.next.Reply(ctx, request)
	o.record(o.meta, started, err, assistant.ErrFormat, "")
	return answer, err
}

type observedEmbedder struct {
	Observer
	meta Meta
	next knowledge.Embedder
}

func (o observedEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	started := o.Now()
	vectors, err := o.next.Embed(ctx, texts)
	o.record(o.meta, started, err, knowledge.ErrFormat, "")
	return vectors, err
}

type observedTranscriber struct {
	Observer
	meta Meta
	next speech.Transcriber
}

func (o observedTranscriber) Transcribe(ctx context.Context, audio speech.Audio) (speech.Transcript, error) {
	started := o.Now()
	heard, err := o.next.Transcribe(ctx, audio)
	o.record(o.meta, started, err, speech.ErrFormat, "")
	return heard, err
}
