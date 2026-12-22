package digest

import (
	"context"
	"errors"
	"testing"
	"time"

	"mamancompta/internal/profile"
)

type fakeSource struct {
	consented map[string]bool
	text      string
	err       error
}

func (f *fakeSource) HasConsent(id string) bool { return f.consented[id] }
func (f *fakeSource) Digest(context.Context, string) (string, error) {
	return f.text, f.err
}

type fakeSender struct {
	sent []string
	fail error
}

func (f *fakeSender) Send(_ context.Context, _, text string) error {
	if f.fail != nil {
		return f.fail
	}
	f.sent = append(f.sent, text)
	return nil
}

type rig struct {
	service *Service
	source  *fakeSource
	sender  *fakeSender
	store   *profile.Memory
	clock   time.Time
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{
		source: &fakeSource{consented: map[string]bool{"m1": true}, text: "Bonsoir."},
		sender: &fakeSender{},
		store:  profile.NewMemory(),
		clock:  time.Date(2026, 12, 10, 19, 0, 0, 0, time.UTC),
	}
	if _, err := r.store.Enroll(context.Background(), "m1"); err != nil {
		t.Fatal(err)
	}
	r.service = NewService(Dependencies{
		Profiles: r.store, Source: r.source, Sender: r.sender, Markers: NewMemoryMarkers(),
		Now: func() time.Time { return r.clock },
	})
	return r
}

func (r *rig) run(t *testing.T) {
	t.Helper()
	_ = r.service.RunDue(context.Background())
}

// FR-032 : le bilan part à l'heure choisie, une seule fois par jour.
func TestTheDigestIsSentOncePerDay(t *testing.T) {
	r := newRig(t)
	r.run(t)
	r.run(t) // reprise après panne ou deuxième passage
	if len(r.sender.sent) != 1 || r.sender.sent[0] != "Bonsoir." {
		t.Fatalf("envois : %v", r.sender.sent)
	}
}

func TestNothingIsSentBeforeTheHour(t *testing.T) {
	r := newRig(t)
	r.clock = time.Date(2026, 12, 10, 18, 59, 0, 0, time.UTC)
	r.run(t)
	if len(r.sender.sent) != 0 {
		t.Fatalf("envois : %v", r.sender.sent)
	}
}

// Un nouveau jour, un nouveau bilan.
func TestTheNextDayGetsItsOwnDigest(t *testing.T) {
	r := newRig(t)
	r.run(t)
	r.clock = r.clock.AddDate(0, 0, 1)
	r.run(t)
	if len(r.sender.sent) != 2 {
		t.Fatalf("envois : %v", r.sender.sent)
	}
}

// FR-018 : pas de consentement, pas de bilan.
func TestNoConsentNoDigest(t *testing.T) {
	r := newRig(t)
	r.source.consented["m1"] = false
	r.run(t)
	if len(r.sender.sent) != 0 {
		t.Fatalf("envois : %v", r.sender.sent)
	}
}

// FR-032 : un bilan arrêté n'est plus envoyé.
func TestADisabledDigestIsNotSent(t *testing.T) {
	r := newRig(t)
	if err := r.store.Save(context.Background(), profile.Profile{MerchantID: "m1", DigestHour: 19}); err != nil {
		t.Fatal(err)
	}
	r.run(t)
	if len(r.sender.sent) != 0 {
		t.Fatalf("envois : %v", r.sender.sent)
	}
}

// FR-010 : une voix en panne est réessayée plus tard, jamais en rafale.
func TestAFailedSendIsRetriedLater(t *testing.T) {
	r := newRig(t)
	r.sender.fail = errors.New("voix indisponible")
	r.run(t)
	r.clock = r.clock.Add(time.Minute)
	r.run(t) // trop tôt pour réessayer
	r.sender.fail = nil
	r.run(t)
	if len(r.sender.sent) != 0 {
		t.Fatalf("réessayé trop tôt : %v", r.sender.sent)
	}
	r.clock = r.clock.Add(RetryDelay)
	r.run(t)
	if len(r.sender.sent) != 1 {
		t.Fatalf("envois : %v", r.sender.sent)
	}
}

// Après trois essais, on s'arrête : l'échec est dit à l'exploitation et non réessayé sans fin.
func TestTheDigestIsGivenUpAfterTheMaximumAttempts(t *testing.T) {
	r := newRig(t)
	r.sender.fail = errors.New("voix indisponible")
	for range MaxAttempts + 2 {
		r.run(t)
		r.clock = r.clock.Add(RetryDelay)
	}
	r.sender.fail = nil
	r.run(t)
	if len(r.sender.sent) != 0 {
		t.Fatalf("envois après abandon : %v", r.sender.sent)
	}
}

func TestADigestThatCannotBeBuiltIsRetried(t *testing.T) {
	r := newRig(t)
	r.source.err = errors.New("journal illisible")
	if err := r.service.RunDue(context.Background()); err == nil {
		t.Fatal("erreur attendue")
	}
	r.source.err = nil
	r.clock = r.clock.Add(RetryDelay)
	r.run(t)
	if len(r.sender.sent) != 1 {
		t.Fatalf("envois : %v", r.sender.sent)
	}
}

func TestMailboxKeepsMessagesPerMerchant(t *testing.T) {
	box := NewMailbox(func() time.Time { return time.Unix(0, 0) })
	_ = box.Send(context.Background(), "m1", "a")
	_ = box.Send(context.Background(), "m2", "b")
	if got := box.Messages("m1"); len(got) != 1 || got[0].Text != "a" {
		t.Fatalf("boîte : %+v", got)
	}
}

func TestRunStopsWithItsContext(t *testing.T) {
	r := newRig(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { r.service.Run(ctx, time.Millisecond); close(done) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run ne s'arrête pas")
	}
	if len(r.sender.sent) != 1 {
		t.Fatalf("envois : %v", r.sender.sent)
	}
}
