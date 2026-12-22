package speech

import (
	"context"
	"errors"
	"sync"
)

// ErrDisabled signale qu'aucun fournisseur de transcription n'est actif (« sans IA »).
var ErrDisabled = errors.New("transcription désactivée")

// Switch est un Transcriber dont le fournisseur change à chaud, depuis le back-office
// (FR-028). Pattern : Proxy. Sans fournisseur, il répond ErrDisabled.
type Switch struct {
	mu      sync.RWMutex
	current Transcriber
}

// Set remplace le fournisseur ; nil désactive la voix.
func (s *Switch) Set(t Transcriber) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = t
}

// Transcribe implémente Transcriber.
func (s *Switch) Transcribe(ctx context.Context, audio Audio) (Transcript, error) {
	s.mu.RLock()
	current := s.current
	s.mu.RUnlock()
	if current == nil {
		return Transcript{}, ErrDisabled
	}
	return current.Transcribe(ctx, audio)
}
