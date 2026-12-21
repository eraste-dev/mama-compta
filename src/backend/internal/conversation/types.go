// Package conversation enchaîne consentement, compréhension, confirmation et journal.
// C'est la couche des cas d'usage, indépendante du canal (simulateur ou WhatsApp).
package conversation

import (
	"sync"
	"time"

	"mamancompta/internal/assistant"
	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/money"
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
	// History : les derniers échanges de la même conversation, pour que l'assistant comprenne une suite (ADR-008).
	// Rempli par l'interface ; jamais écrit au journal.
	History []assistant.Turn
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
	// who : le nom répondu à la question « à qui ? » ; whoAsked : on a déjà demandé, une seule fois.
	who      string
	whoAsked bool
	// credit, named, amount : lus par le modèle puis contrôlés par le code (understand.go). Le montant est
	// déjà calculé et borné ; zéro signifie « à lire dans la phrase ».
	credit bool
	named  string
	amount money.Amount
	// quantity et askEach : une quantité est dite sans dire si le montant est un total ou un prix à l'unité ;
	// on pose la question avant de relire (amount reste alors le montant dit, non multiplié).
	quantity int
	askEach  bool
	// natureKnown : la nature d'une dépense est dite, inutile de la redemander (FR-033).
	natureKnown bool
}

// utterance est une phrase comprise à moitié : l'écriture préparée, le texte où lire le montant
// et le droit de demander ce montant s'il manque.
type utterance struct {
	draft  entries.Draft
	text   string
	mayAsk bool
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
	// needsShape : « j'ai fait 25 000 » attend « une vente » ou « le total » ; needsKind : un total
	// de dépenses attend sa nature. origin est la phrase à reprendre avec la réponse (FR-033).
	needsShape, needsKind bool
	needsEach             bool // « en tout » ou « chacun » attendu
	origin                Message
	// fixed : le montant est calculé (différence d'un total), une correction ne le change pas.
	fixed bool
	// needsWho : le nom d'un crédit est demandé ; said est ce qui avait été compris (FR-034).
	needsWho bool
	said     heard
	// digest : la proposition change le bilan du soir (FR-032).
	digest *digestChange
	// cancelSettlement : la proposition annule ce règlement.
	cancelSettlement string
	// settle : la proposition règle ce crédit. choices : plusieurs crédits possibles, on
	// demande lequel (FR-034).
	settle  *openCredit
	choices []openCredit
}

// asksInWords : la question attend une réponse libre, pas oui ou non, donc pas de boutons.
func (p proposal) asksInWords() bool {
	return p.needsWho || p.needsAmount || p.needsShape || p.needsKind || p.needsEach || len(p.choices) > 0
}

// isFixed : seul « oui » ou « non » résout la proposition, un montant dit ne la corrige pas.
func (p proposal) isFixed() bool {
	return p.cancelID != "" || p.cancelSettlement != "" || p.fixed || p.digest != nil
}

// waitsToWrite : la proposition attend le « oui » d'une écriture ou d'un règlement, donc pas encore comptée.
func (p proposal) waitsToWrite() bool {
	return p.digest == nil && !p.erase && p.cancelID == "" && p.cancelSettlement == "" &&
		(p.draft.Kind != 0 || p.settle != nil)
}

// digestChange est le changement de bilan du soir qui attend sa confirmation.
type digestChange struct {
	enabled bool
	hour    int
	setHour bool
}

// openCredit est une vente ou un achat à crédit dont il reste quelque chose à régler (FR-034).
type openCredit struct {
	entry entries.Entry
	left  money.Amount
}

// session est l'état d'une commerçante. Perdu à l'arrêt tant qu'il n'y a pas de base.
type session struct {
	mu            sync.Mutex // un message à la fois pour cette commerçante
	consent       *Consent
	consentAsked  bool
	consentLoaded bool // l'accord a déjà été cherché dans le stockage
	proposal      *proposal
	replies       map[string]string // réponse déjà donnée par identifiant de message
	replyOrder    []string          // ordre d'arrivée, pour oublier les plus anciennes
	unclear       int               // « répétez » de suite, remis à zéro dès qu'on comprend (FR-016)
}

// reset remet la session à neuf après un effacement (FR-019) : seul l'accusé du message en cours sera retenu.
// Le verrou n'est jamais remplacé : l'appelant le tient encore et le libérera (une copie l'aurait remis à zéro).
func (s *session) reset() {
	s.consent = nil
	s.consentAsked = false
	s.consentLoaded = false
	s.proposal = nil
	s.replies = map[string]string{}
	s.replyOrder = nil
	s.unclear = 0
}
