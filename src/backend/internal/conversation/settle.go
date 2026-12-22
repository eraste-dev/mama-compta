package conversation

import (
	"context"
	"regexp"
	"strings"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/money"
)

// Le règlement d'un crédit (FR-034, D1) : « Mariam m'a payé » règle une vente à crédit,
// « j'ai payé le fournisseur » un achat à crédit. Sans crédit ouvert, « j'ai payé » reste
// une dépense ordinaire : un règlement n'est supposé que s'il y a quelque chose à régler.
var (
	incomingWords = regexp.MustCompile(
		`m'a (?:payé|donné|remboursé|réglé|versé|rendu)|` +
			`m'ont (?:payé|donné|remboursé|réglé|versé)|j'ai encaissé`)
	outgoingWords = regexp.MustCompile(`j'ai (?:payé|réglé|remboursé)`)
	ownerWords    = regexp.MustCompile(`^(?:votre|vos) `)
)

// settlementKind dit quelle sorte de crédit la phrase règle : une vente (on a payé la
// commerçante) ou un achat (c'est elle qui a payé). Zéro : ce n'est pas un règlement.
func settlementKind(text string) entries.Kind {
	switch {
	case incomingWords.MatchString(text):
		return entries.Sale
	case outgoingWords.MatchString(text):
		return entries.Purchase
	}
	return 0
}

// trySettlement lit un règlement dans la phrase. handled est faux quand la phrase n'en est pas
// un (par exemple une dépense) : le moteur poursuit alors son aiguillage normal.
func (e *Engine) trySettlement(
	ctx context.Context, s *session, msg Message, text string,
) (reply string, handled bool, err error) {
	kind := settlementKind(text)
	if kind == 0 {
		return "", false, nil
	}
	open, err := e.openCredits(ctx, msg.MerchantID, kind)
	if err != nil {
		return "", true, err
	}
	named := namedIn(open, text)
	if kind == entries.Purchase && len(named) == 0 && !asksAboutSupplier(open, text) {
		return "", false, nil
	}
	if len(named) == 0 {
		named = open
	}
	return e.settlementReply(s, msg, kind, named), true, nil
}

// asksAboutSupplier : « j'ai payé le fournisseur » règle un achat à crédit seulement s'il y en a un d'ouvert.
func asksAboutSupplier(open []openCredit, text string) bool {
	return len(open) > 0 && strings.Contains(text, "fournisseur")
}

// settlementReply propose le règlement, demande lequel s'il y en a plusieurs, ou dit qu'il
// n'y a rien à régler. Rien n'est écrit ici (FR-007).
func (e *Engine) settlementReply(s *session, msg Message, kind entries.Kind, candidates []openCredit) string {
	s.proposal = nil
	amount, err := money.Parse(normalize(msg.Text))
	if err != nil && err != money.ErrNoAmount { //nolint:errorlint // sentinelle comparée telle quelle
		return messages.Repeat
	}
	switch len(candidates) {
	case 0:
		return e.offerCashSale(s, msg.MerchantID, amount)
	case 1:
		return e.proposeSettlement(s, candidates[0], amount)
	}
	draft := entries.Draft{MerchantID: msg.MerchantID, Author: msg.MerchantID, Kind: kind}
	s.proposal = e.newProposal(draft, amount)
	s.proposal.choices = candidates
	return askWhich(kind, candidates)
}

// offerCashSale : aucun crédit ne correspond. Avec un montant, on propose de noter une vente comptant.
func (e *Engine) offerCashSale(s *session, merchantID string, amount money.Amount) string {
	if amount > 0 {
		draft := entries.Draft{
			MerchantID: merchantID, Author: merchantID, Kind: entries.Sale, OccurredOn: e.today(),
		}
		s.proposal = e.newProposal(draft, amount)
	}
	return messages.NoCredit(amount)
}

// openCredits liste les crédits d'une nature dont il reste quelque chose à régler.
func (e *Engine) openCredits(
	ctx context.Context, merchantID string, kind entries.Kind,
) ([]openCredit, error) {
	books, err := e.Books(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	var open []openCredit
	for _, entry := range books.Entries {
		left := entries.LeftToSettle(entry, books.Settlements)
		if entry.Payment == entries.Pending && entry.Kind == kind && left > 0 {
			open = append(open, openCredit{entry: entry, left: left})
		}
	}
	return open, nil
}

// namedIn garde les crédits dont le tiers est cité dans la phrase.
func namedIn(open []openCredit, text string) []openCredit {
	var named []openCredit
	for _, credit := range open {
		if key := nameKey(credit.entry.Counterparty); key != "" && strings.Contains(text, key) {
			named = append(named, credit)
		}
	}
	return named
}

// nameKey met le nom en minuscules et sans « votre » : « votre fournisseur » se dit « le fournisseur ».
func nameKey(who string) string {
	return ownerWords.ReplaceAllString(strings.ToLower(strings.TrimSpace(who)), "")
}

// askWhich demande de qui il s'agit quand les noms diffèrent, sinon de quelle opération (par son reste).
func askWhich(kind entries.Kind, choices []openCredit) string {
	names := map[string]bool{}
	left := make([]money.Amount, len(choices))
	for i, credit := range choices {
		names[nameKey(credit.entry.Counterparty)] = true
		left[i] = credit.left
	}
	if len(names) == len(choices) && !names[""] {
		return messages.AskWho(kind)
	}
	return messages.AskWhich(left)
}

// proposeSettlement relit le règlement d'un crédit. Sans montant dit, c'est le solde.
func (e *Engine) proposeSettlement(s *session, credit openCredit, said money.Amount) string {
	amount := said
	if amount == 0 {
		amount = credit.left
	}
	s.proposal = e.newProposal(credit.entry.Draft, amount)
	s.proposal.settle = &credit
	return e.readSettlement(s, amount)
}

// readSettlement relit le règlement ; au-delà du reste dû, il propose le solde à la place.
func (e *Engine) readSettlement(s *session, amount money.Amount) string {
	credit := s.proposal.settle
	if amount > credit.left {
		s.proposal.pending = confirmation.New(credit.left, e.now().Add(confirmationDelay))
		return messages.SettlementOver(credit.entry.Kind, credit.left, credit.entry.Counterparty)
	}
	s.proposal.pending = confirmation.New(amount, e.now().Add(confirmationDelay))
	return messages.ReadBackSettlement(messages.SettlementReading{
		Kind: credit.entry.Kind, Amount: amount, Who: credit.entry.Counterparty,
	})
}

// chooseCredit retient le crédit désigné par un nom ou par un montant, sinon redemande.
func (e *Engine) chooseCredit(s *session, current proposal, text string) string {
	if confirmation.Answer(text) == confirmation.Cancelled {
		s.proposal = nil
		return messages.NotNoted
	}
	picked := namedIn(current.choices, normalize(text))
	if len(picked) != 1 {
		picked = withAmount(current.choices, normalize(text))
	}
	if len(picked) != 1 {
		return askWhich(current.draft.Kind, current.choices)
	}
	return e.proposeSettlement(s, picked[0], current.pending.Amount)
}

// withAmount garde les crédits dont le reste ou le montant d'origine est celui dit.
func withAmount(choices []openCredit, text string) []openCredit {
	said, err := money.Parse(text)
	if err != nil {
		return nil
	}
	var picked []openCredit
	for _, credit := range choices {
		if credit.left == said || credit.entry.Amount == said {
			picked = append(picked, credit)
		}
	}
	return picked
}
