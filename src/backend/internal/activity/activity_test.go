package activity

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"mamancompta/internal/assistant"
	"mamancompta/internal/speech"
	"mamancompta/internal/understanding"
)

var t0 = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "délai" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

var _ net.Error = timeoutErr{}

// FR-044 : chaque panne a son code, et une annulation n'est pas une panne.
func TestClassifyGivesEachFailureItsOwnResult(t *testing.T) {
	cases := map[string]struct {
		err  error
		want Result
	}{
		"réussi":      {nil, OK},
		"annulé":      {fmt.Errorf("x : %w", context.Canceled), Canceled},
		"délai":       {fmt.Errorf("x : %w", context.DeadlineExceeded), Timeout},
		"réseau lent": {fmt.Errorf("x : %w", timeoutErr{}), Timeout},
		"illisible":   {fmt.Errorf("x : %w", understanding.ErrFormat), BadFormat},
		"autre":       {errors.New("statut 500"), Failed},
	}
	for name, c := range cases {
		if got := Classify(c.err, understanding.ErrFormat); got != c.want {
			t.Errorf("%s : %q, voulu %q", name, got, c.want)
		}
	}
}

type memorySink struct {
	mu     sync.Mutex
	events []Event
}

func (s *memorySink) Record(e Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
}

type fakeInterpreter struct {
	found understanding.Interpretation
	err   error
}

func (f fakeInterpreter) Interpret(context.Context, string) (understanding.Interpretation, error) {
	return f.found, f.err
}

func observer(sink Sink, clock *time.Time) Observer {
	return Observer{Sink: sink, Now: func() time.Time { *clock = clock.Add(1200 * time.Millisecond); return *clock }}
}

// FR-044 : la trace dit qui, combien de temps et quoi, jamais la phrase.
func TestAnObservedCallLeavesATraceWithoutTheSentence(t *testing.T) {
	sink, clock := &memorySink{}, t0
	inner := fakeInterpreter{found: understanding.Interpretation{Intent: understanding.Sale, AmountText: "2500 francs", Product: "riz"}}
	meta := Meta{Action: Understanding, Provider: "local", Model: "qwen", Rank: 1}

	found, err := observer(sink, &clock).Interpreter(meta, inner).Interpret(context.Background(), "j'ai vendu du riz à Awa")

	if err != nil || found.Intent != understanding.Sale {
		t.Fatalf("l'appel doit passer tel quel : %+v %v", found, err)
	}
	if len(sink.events) != 1 {
		t.Fatalf("traces : %+v", sink.events)
	}
	got := sink.events[0]
	if got.Provider != "local" || got.Model != "qwen" || got.Rank != 1 || got.Result != OK ||
		got.DurationMs != 1200 || got.Intent != "sale" || got.Action != Understanding {
		t.Errorf("trace : %+v", got)
	}
}

func TestAFailedCallKeepsItsErrorAndHasNoIntent(t *testing.T) {
	sink, clock := &memorySink{}, t0
	boom := errors.New("fournisseur : statut 503")
	inner := fakeInterpreter{found: understanding.Interpretation{Intent: understanding.Sale}, err: boom}

	_, err := observer(sink, &clock).Interpreter(Meta{Action: Understanding}, inner).Interpret(context.Background(), "x")

	if !errors.Is(err, boom) {
		t.Fatalf("l'erreur doit rester celle du modèle : %v", err)
	}
	if got := sink.events[0]; got.Result != Failed || got.Intent != "" {
		t.Errorf("trace : %+v", got)
	}
}

// Une valeur d'intention étrangère à un code court n'est jamais gardée.
func TestAnOddIntentIsNotKept(t *testing.T) {
	sink, clock := &memorySink{}, t0
	inner := fakeInterpreter{found: understanding.Interpretation{Intent: "j'ai vendu du riz à Awa"}}

	_, _ = observer(sink, &clock).Interpreter(Meta{Action: Understanding}, inner).Interpret(context.Background(), "x")

	if sink.events[0].Intent != "" {
		t.Errorf("intention gardée : %q", sink.events[0].Intent)
	}
}

type fakeAssistant struct{ err error }

func (f fakeAssistant) Reply(context.Context, assistant.Request) (string, error) {
	return "réponse", f.err
}

type fakeTranscriber struct{ err error }

func (f fakeTranscriber) Transcribe(context.Context, speech.Audio) (speech.Transcript, error) {
	return speech.Transcript{}, f.err
}

func TestEachKindOfModelIsObserved(t *testing.T) {
	sink, clock := &memorySink{}, t0
	o := observer(sink, &clock)

	_, _ = o.Assistant(Meta{Action: Chat}, fakeAssistant{err: assistant.ErrFormat}).Reply(context.Background(), assistant.Request{})
	_, _ = o.Transcriber(Meta{Action: Transcription}, fakeTranscriber{err: speech.ErrFormat}).Transcribe(context.Background(), speech.Audio{})

	if len(sink.events) != 2 || sink.events[0].Result != BadFormat || sink.events[1].Result != BadFormat ||
		sink.events[0].Action != Chat || sink.events[1].Action != Transcription {
		t.Errorf("traces : %+v", sink.events)
	}
}

func TestWithoutASinkTheModelIsReturnedUntouched(t *testing.T) {
	inner := fakeInterpreter{}
	if _, same := (Observer{}).Interpreter(Meta{}, inner).(fakeInterpreter); !same {
		t.Error("le modèle doit rester tel quel sans destination de traces")
	}
}

// FR-044 : une panne du stockage ne doit jamais gêner la conversation.
type failingRepo struct{ *Memory }

func (failingRepo) Append(context.Context, []Event) error { return errors.New("disque plein") }

func TestRecordNeverBlocksOrFailsWhenStorageIsBroken(t *testing.T) {
	recorder := NewRecorder(failingRepo{NewMemory()}, func() time.Time { return t0 })
	done := make(chan struct{})
	go func() {
		for i := 0; i < queueSize*3; i++ {
			recorder.Record(Event{At: t0, Action: Chat, Result: OK})
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Record bloque")
	}
	recorder.Close()
}

func TestTheRecorderWritesWhatItReceivedBeforeClosing(t *testing.T) {
	repo := NewMemory()
	recorder := NewRecorder(repo, func() time.Time { return t0 })
	recorder.Record(Event{At: t0, Action: Chat, Provider: "p", Model: "m", Result: OK})
	recorder.Record(Event{At: t0, Action: Help, Provider: "p", Model: "m", Result: Failed})

	recorder.Close()

	got, _ := repo.List(context.Background(), Filter{})
	if len(got) != 2 {
		t.Fatalf("traces écrites : %+v", got)
	}
}

func TestTheRecorderPurgesOldTracesAtStart(t *testing.T) {
	repo := NewMemory()
	_ = repo.Append(context.Background(), []Event{{At: t0.Add(-31 * 24 * time.Hour), Action: Chat}, {At: t0.Add(-time.Hour), Action: Chat}})

	NewRecorder(repo, func() time.Time { return t0 }).Close()

	if got, _ := repo.List(context.Background(), Filter{}); len(got) != 1 {
		t.Fatalf("après purge : %+v", got)
	}
}

func TestServiceFiltersAndBoundsTheList(t *testing.T) {
	repo := NewMemory()
	_ = repo.Append(context.Background(), []Event{
		{At: t0, Action: Chat, Provider: "p", Result: OK}, {At: t0, Action: Chat, Provider: "p", Result: Failed},
		{At: t0, Action: Help, Provider: "q", Result: Failed},
	})
	service := NewService(repo, func() time.Time { return t0 }, nil)

	got, err := service.Recent(context.Background(), Filter{Action: Chat, Result: Failed})

	if err != nil || len(got) != 1 || got[0].Provider != "p" {
		t.Fatalf("filtre : %+v %v", got, err)
	}
}

type fakeAuditor struct {
	actors []string
	err    error
}

func (f *fakeAuditor) RecordClear(actor string) error {
	f.actors = append(f.actors, actor)
	return f.err
}

// FR-031 : vider les logs se trace dans le journal d'audit, qui ne se vide pas.
func TestClearingIsTracedThenEmptiesTheLogs(t *testing.T) {
	repo, audit := NewMemory(), &fakeAuditor{}
	_ = repo.Append(context.Background(), []Event{{At: t0, Action: Chat}})

	err := NewService(repo, func() time.Time { return t0 }, audit).Clear(context.Background(), "admin")

	if got, _ := repo.List(context.Background(), Filter{}); err != nil || len(got) != 0 || len(audit.actors) != 1 || audit.actors[0] != "admin" {
		t.Fatalf("err %v, traces %+v, audit %v", err, got, audit.actors)
	}
}

func TestNothingIsClearedWhenTheAuditTraceFails(t *testing.T) {
	repo := NewMemory()
	_ = repo.Append(context.Background(), []Event{{At: t0, Action: Chat}})

	err := NewService(repo, func() time.Time { return t0 }, &fakeAuditor{err: errors.New("disque")}).Clear(context.Background(), "admin")

	if got, _ := repo.List(context.Background(), Filter{}); err == nil || len(got) != 1 {
		t.Fatalf("err %v, traces %+v", err, got)
	}
}
