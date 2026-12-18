package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/conversation"
	"mamancompta/internal/entries"
	"mamancompta/internal/reporting"
)

var merchantIDPattern = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

var kindCodes = map[entries.Kind]string{
	entries.Sale: "sale", entries.Purchase: "purchase", entries.BusinessExpense: "business_expense",
	entries.PersonalExpense: "personal_expense", entries.Savings: "savings",
}

// postMessage reçoit une phrase du simulateur et retourne la réponse à dire.
func (config Config) postMessage(c *gin.Context) {
	var body messageRequest
	if c.ShouldBindJSON(&body) != nil || !merchantIDPattern.MatchString(body.MerchantID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	if !config.known(c, body.MerchantID) {
		return
	}
	msg := conversation.Message{
		ID: body.MessageID, MerchantID: body.MerchantID, Text: body.Text, Doubtful: body.Doubtful,
		History: config.history(c, body.MerchantID, body.ChatID),
	}
	// Le dit est rangé avant le traitement, la réponse après : si la demande efface les données (FR-019),
	// la conversation a disparu et la réponse ne la recrée pas.
	config.rememberSaid(c, body.MerchantID, body.ChatID, body.Text)
	reply, err := config.Engine.Handle(c.Request.Context(), msg)
	if err != nil {
		fail(c, err)
		return
	}
	config.rememberReply(c, body.MerchantID, body.ChatID, reply)
	c.JSON(http.StatusOK, replyOf(reply, config.Engine.Expectation(body.MerchantID)))
}

// getJournal retourne les écritures en vigueur et les résultats (FR-009, FR-011).
func (config Config) getJournal(c *gin.Context) {
	merchantID := c.Param("merchantId")
	if !merchantIDPattern.MatchString(merchantID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	if !config.known(c, merchantID) {
		return
	}
	books, err := config.Engine.Books(c.Request.Context(), merchantID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, config.view(books))
}

func (config Config) view(books reporting.Books) journalView {
	active := books.Entries
	summary := func(period reporting.Period) resultView {
		s := reporting.Summarize(books, period, config.Now())
		return resultView{Net: int64(s.Net), HasData: s.HasData}
	}
	view := journalView{
		Entries: []entryView{},
		Day:     summary(reporting.Day), Week: summary(reporting.Week), Month: summary(reporting.Month),
	}
	for _, e := range active {
		view.Entries = append(view.Entries, entryOf(e, books.Settlements))
	}
	owed := reporting.Summarize(books, reporting.Day, config.Now())
	view.ToCollect, view.ToPay = int64(owed.ToCollect), int64(owed.ToPay)
	return view
}

// entryOf présente une écriture avec son crédit, son jour et ce qui reste à régler.
func entryOf(e entries.Entry, settlements []entries.Settlement) entryView {
	view := entryView{
		ID: e.ID, Kind: kindCodes[e.Kind], Amount: int64(e.Amount), Label: e.Label, RecordedAt: e.RecordedAt,
		OccurredOn: e.Day().Format(time.DateOnly), Estimated: e.Estimated,
		Pending: e.Payment == entries.Pending, Counterparty: e.Counterparty,
	}
	if view.Pending {
		view.Left = int64(entries.LeftToSettle(e, settlements))
	}
	return view
}

// fail journalise le détail et ne renvoie qu'un message neutre.
func fail(c *gin.Context, err error) {
	if errors.Is(err, conversation.ErrTooManySessions) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "service saturé"})
		return
	}
	slog.Error("échec du traitement", "error", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "erreur interne"})
}

func replyOf(reply string, expected conversation.Expectation) replyView {
	view := replyView{Reply: reply, Expects: string(expected.Answer)}
	if expected.Kind != 0 {
		view.Proposal = &proposalView{Kind: kindCodes[expected.Kind], Amount: int64(expected.Amount)}
	}
	return view
}
