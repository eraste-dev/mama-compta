package httpapi

import (
	"github.com/gin-gonic/gin"

	"mamancompta/internal/assistant"
)

// historyTurns : combien de derniers échanges sont rendus à l'assistant (ADR-008).
const historyTurns = 8

// history relit les derniers échanges de la conversation, avant que la phrase du moment n'y soit rangée.
// Sans conversation ou sans service, l'assistant répond sans contexte : jamais une erreur pour la commerçante.
func (config Config) history(c *gin.Context, merchantID, chatID string) []assistant.Turn {
	if config.Chats == nil || chatID == "" {
		return nil
	}
	lines, err := config.Chats.Open(c.Request.Context(), merchantID, chatID)
	if err != nil {
		return nil
	}
	if len(lines) > historyTurns {
		lines = lines[len(lines)-historyTurns:]
	}
	turns := make([]assistant.Turn, 0, len(lines))
	for _, l := range lines {
		turns = append(turns, assistant.Turn{Author: string(l.Author), Text: l.Text})
	}
	return turns
}
