package conversation

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/reporting"
)

const maxNameLength = 40

var (
	noName      = regexp.MustCompile(`^(?:non|personne|aucun|pas de nom|sans nom)(?:[^\p{L}]|$)`)
	nameLeading = regexp.MustCompile(`(?i)^(?:à|chez|c'est|pour)\s+`)
)

// latestSettlementCancel propose d'annuler le dernier règlement s'il est plus récent que la dernière
// écriture : « annulez le dernier » vise ce qui a été noté en dernier (FR-008, FR-034).
func (e *Engine) latestSettlementCancel(s *session, books reporting.Books) (string, bool) {
	if len(books.Settlements) == 0 || len(books.Entries) == 0 {
		return "", false
	}
	last := books.Entries[len(books.Entries)-1]
	latest := slices.MaxFunc(books.Settlements, func(a, b entries.Settlement) int {
		return a.RecordedAt.Compare(b.RecordedAt)
	})
	if !latest.RecordedAt.After(last.RecordedAt) {
		return "", false
	}
	index := slices.IndexFunc(books.Entries, func(en entries.Entry) bool { return en.ID == latest.EntryID })
	if index < 0 {
		return "", false
	}
	origin := books.Entries[index]
	s.proposal = e.newProposal(origin.Draft, latest.Amount)
	s.proposal.cancelSettlement = latest.ID
	return messages.ConfirmCancelSettlement(latest.Amount, origin.Counterparty), true
}

// commitSettlementCancel ajoute la ligne d'annulation du règlement après le « oui » (NFR-010).
func (e *Engine) commitSettlementCancel(ctx context.Context, s *session, msg Message) (string, error) {
	current := *s.proposal
	_, err := e.journal.CancelSettlement(ctx, entries.SettlementChange{
		MerchantID: msg.MerchantID, SettlementID: current.cancelSettlement, Author: msg.MerchantID,
	})
	if errors.Is(err, entries.ErrNotActive) {
		s.proposal = nil
		return messages.Repeat, nil
	}
	if err != nil {
		return "", err
	}
	s.proposal = nil
	return messages.CancelDone, nil
}

// askCreditWho demande une seule fois le nom d'un crédit dit sans nom (FR-034).
func (e *Engine) askCreditWho(s *session, msg Message, said heard, draft entries.Draft) string {
	s.proposal = e.newProposal(draft, 0)
	s.proposal.needsWho, s.proposal.origin, s.proposal.said = true, msg, said
	return messages.AskCreditWho(draft.Kind)
}

// chooseWho reprend la phrase d'origine avec le nom répondu ; « personne » la laisse sans nom.
func (e *Engine) chooseWho(ctx context.Context, s *session, current proposal, msg Message) (string, error) {
	text := strings.TrimSpace(msg.Text)
	said := current.said
	said.whoAsked = true
	switch name := nameLeading.ReplaceAllString(text, ""); {
	case skipsName(text):
		said.who = ""
	case name == "" || utf8.RuneCountInString(name) > maxNameLength:
		return messages.AskCreditWho(current.draft.Kind), nil
	default:
		said.who = addressed(name)
	}
	return e.propose(ctx, s, current.origin, said)
}

// skipsName : la réponse dit qu'il n'y a pas de nom à noter.
func skipsName(text string) bool {
	said := normalize(text)
	return confirmation.Answer(said) == confirmation.Cancelled || noName.MatchString(said)
}
