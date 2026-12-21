package conversation

import (
	"mamancompta/internal/assistant"
	"mamancompta/internal/understanding"
)

// wiring regroupe les services facultatifs du moteur. Il est remplacé en bloc (copie puis échange
// atomique) : un traitement en cours garde l'ancien jeu jusqu'au bout, et le back-office peut changer
// de fournisseur à chaud (FR-028, FR-043) sans bloquer ni être bloqué par une conversation.
type wiring struct {
	// interpreter : sans lui, seules les règles lisent la phrase (FR-003, ADR-007).
	interpreter understanding.Interpreter
	// assistant : sans lui, une question hors comptabilité fait seulement répéter (ADR-008).
	assistant assistant.Assistant
	// help : les textes d'aide donnés à l'assistant (ADR-008).
	help Helper
	// reviewer : sans lui, un message douteux fait seulement répéter (FR-016).
	reviewer Reviewer
	// profiles : sans lui, pas de bilan du soir automatique (FR-032).
	profiles Profiles
	// consents : sans lui, l'accord ne survit pas au redémarrage (FR-018).
	consents Consents
}

// wired retourne le jeu de services en vigueur ; ne jamais le modifier.
func (e *Engine) wired() *wiring { return e.wiring.Load() }

// rewire remplace un service : copie du jeu courant, modification, échange atomique.
func (e *Engine) rewire(change func(*wiring)) {
	e.wiringMu.Lock()
	defer e.wiringMu.Unlock()
	next := *e.wiring.Load()
	change(&next)
	e.wiring.Store(&next)
}
