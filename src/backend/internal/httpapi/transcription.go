package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/speech"
)

// postTranscription reçoit un vocal brut et retourne le texte (FR-001, FR-002).
// Le texte suit ensuite le chemin ordinaire de /api/messages. Rien n'est conservé.
func (config Config) postTranscription(c *gin.Context) {
	if config.Transcriber == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "voix non configurée"})
		return
	}
	data, err := io.ReadAll(c.Request.Body)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "vocal trop long"})
		return
	}
	if err != nil || len(data) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	transcript, err := config.Transcriber.Transcribe(c.Request.Context(),
		speech.Audio{Data: data, Type: c.ContentType()})
	if errors.Is(err, speech.ErrDisabled) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "voix non configurée"})
		return
	}
	if err != nil {
		slog.Error("échec de la transcription", "error", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "transcription indisponible"})
		return
	}
	c.JSON(http.StatusOK, transcriptionView{Text: transcript.Text, Doubtful: transcript.Doubtful})
}
