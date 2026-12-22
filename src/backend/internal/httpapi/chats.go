package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/chat"
)

type chatView struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Pinned    bool      `json:"pinned"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type chatLineView struct {
	Author string `json:"author"`
	Text   string `json:"text"`
}

// chatPatch change le titre et/ou l'épinglage ; un champ absent n'est pas touché.
type chatPatch struct {
	Title  *string `json:"title"`
	Pinned *bool   `json:"pinned"`
}

// mountChats ajoute la gestion des conversations (FR-039). Sans service, ces adresses n'existent pas.
func (config Config) mountChats(router *gin.Engine) {
	if config.Chats == nil {
		return
	}
	group := router.Group("/api/merchants/:merchantId/chats")
	group.GET("", config.listChats)
	group.GET("/:chatId", config.openChat)
	group.PATCH("/:chatId", config.patchChat)
	group.DELETE("/:chatId", config.deleteChat)
}

// chatScope valide la commerçante et vérifie qu'elle existe ; faux si la réponse est déjà écrite.
func (config Config) chatScope(c *gin.Context) (string, bool) {
	merchantID := c.Param("merchantId")
	if !merchantIDPattern.MatchString(merchantID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return "", false
	}
	c.Header("Cache-Control", "no-store")
	return merchantID, config.known(c, merchantID)
}

// chatFailure traduit une erreur du service. Une conversation inexistante et celle d'une autre
// commerçante donnent la même réponse « introuvable » (NFR-005).
func chatFailure(c *gin.Context, err error) {
	switch {
	case errors.Is(err, chat.ErrNotFound), errors.Is(err, chat.ErrInvalidID):
		c.JSON(http.StatusNotFound, gin.H{"error": "conversation introuvable"})
	case errors.Is(err, chat.ErrInvalidTitle):
		c.JSON(http.StatusBadRequest, gin.H{"error": "titre invalide"})
	default:
		fail(c, err)
	}
}

func (config Config) listChats(c *gin.Context) {
	merchantID, ok := config.chatScope(c)
	if !ok {
		return
	}
	chats, err := config.Chats.List(c.Request.Context(), merchantID)
	if err != nil {
		chatFailure(c, err)
		return
	}
	views := make([]chatView, 0, len(chats))
	for _, item := range chats {
		views = append(views, chatView{ID: item.ID, Title: item.Title, Pinned: item.Pinned, UpdatedAt: item.UpdatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"chats": views})
}

func (config Config) openChat(c *gin.Context) {
	merchantID, ok := config.chatScope(c)
	if !ok {
		return
	}
	lines, err := config.Chats.Open(c.Request.Context(), merchantID, c.Param("chatId"))
	if err != nil {
		chatFailure(c, err)
		return
	}
	views := make([]chatLineView, 0, len(lines))
	for _, line := range lines {
		views = append(views, chatLineView{Author: line.Author, Text: line.Text})
	}
	c.JSON(http.StatusOK, gin.H{"lines": views})
}

func (config Config) patchChat(c *gin.Context) {
	merchantID, ok := config.chatScope(c)
	if !ok {
		return
	}
	var body chatPatch
	if c.ShouldBindJSON(&body) != nil || (body.Title == nil && body.Pinned == nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	chatID, ctx := c.Param("chatId"), c.Request.Context()
	if body.Title != nil {
		if err := config.Chats.Rename(ctx, merchantID, chatID, *body.Title); err != nil {
			chatFailure(c, err)
			return
		}
	}
	if body.Pinned != nil {
		if err := config.Chats.Pin(ctx, merchantID, chatID, *body.Pinned); err != nil {
			chatFailure(c, err)
			return
		}
	}
	c.Status(http.StatusNoContent)
}

func (config Config) deleteChat(c *gin.Context) {
	merchantID, ok := config.chatScope(c)
	if !ok {
		return
	}
	if err := config.Chats.Delete(c.Request.Context(), merchantID, c.Param("chatId")); err != nil {
		chatFailure(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// remember garde l'échange dans la conversation ; ne fait jamais échouer le message (le journal compte plus
// que l'historique). L'erreur est journalisée sans le texte (NFR-005).
func (config Config) rememberSaid(c *gin.Context, merchantID, chatID, text string) {
	if config.Chats == nil || chatID == "" {
		return
	}
	if err := config.Chats.Said(c.Request.Context(), merchantID, chatID, text); err != nil {
		slog.WarnContext(c.Request.Context(), "conversation non enregistrée", "error", err)
	}
}

func (config Config) rememberReply(c *gin.Context, merchantID, chatID, text string) {
	if config.Chats == nil || chatID == "" {
		return
	}
	// ErrNotFound est normal : la conversation a été effacée par la demande elle-même (FR-019).
	if err := config.Chats.Replied(c.Request.Context(), merchantID, chatID, text); err != nil && !errors.Is(err, chat.ErrNotFound) {
		slog.WarnContext(c.Request.Context(), "réponse non enregistrée", "error", err)
	}
}
