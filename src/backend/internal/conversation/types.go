// Package conversation enchaîne consentement, compréhension, confirmation et journal.
// C'est la couche des cas d'usage, indépendante du canal (simulateur ou WhatsApp).
package conversation

import (
	"time"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
)

const (
	// confirmationDelay : au-delà, un « oui » ne confirme plus rien (FR-007).
	confirmationDelay = 15 * time.Minute
	// consentTextVersion identifie le texte lu (messages.AskConsent), FR-018.
	consentTextVersion = "2026-12-10"
)

// Message est une phrase reçue d'une commerçante, déjà transcrite.
type Message struct {
	ID         string // identifiant du canal, contre les doublons
	MerchantID string
	Text       string
	// Doubtful : la transcription doute d'elle-même (FR-016). Le message ne sert alors à
	// rien d'autre qu'à une revue humaine : il ne confirme ni n'écrit jamais.
	Doubtful bool
}

// Consent trace l'accord oral (FR-018).
type Consent struct {
	At          time.Time
	TextVersion string
	MessageID   string
}

// heard est ce qui a été compris d'une opération, par les règles ou par le modèle.
type heard struct {
	kind  entries.Kind
	label string
	// askAmount : l'opération vient des règles, donc sûre ; sans montant, on le demande.
	// Venue du modèle, une phrase sans montant fait seulement répéter (FR-004).
	askAmount bool
}

// proposal est ce qui attend une réponse : une écriture ou une annulation.
type proposal struct {
	pending    confirmation.Pending
	draft      entries.Draft
	cancelID   string // non vide : la proposition annule cette écriture
	needsScale bool   // montant ambigu : « mille » ou « francs » attendu
	// needsAmount : l'opération est comprise mais le montant manque, sans écriture à relire.
	needsAmount bool
	erase       bool // la proposition efface toutes les données (FR-019)
}

// session est l'état d'une commerçante. Perdu à l'arrêt tant qu'il n'y a pas de base.
type session struct {
	consent      *Consent
	consentAsked bool
	proposal     *proposal
	replies      map[string]string // réponse déjà donnée par identifiant de message
	replyOrder   []string          // ordre d'arrivée, pour oublier les plus anciennes
	unclear      int               // « répétez » de suite, remis à zéro dès qu'on comprend (FR-016)
}
