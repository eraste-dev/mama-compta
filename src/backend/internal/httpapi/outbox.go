package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type outgoingView struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

// getOutbox retourne les messages envoyés par le système à une commerçante, par exemple le bilan
// du soir (FR-032). Facultatif : sans boîte branchée, l'adresse répond 404.
func (config Config) getOutbox(c *gin.Context) {
	merchantID := c.Param("merchantId")
	if config.Outbox == nil {
		c.Status(http.StatusNotFound)
		return
	}
	if !merchantIDPattern.MatchString(merchantID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	if !config.known(c, merchantID) {
		return
	}
	list := []outgoingView{}
	for _, m := range config.Outbox.Messages(merchantID) {
		list = append(list, outgoingView{At: m.At, Text: m.Text})
	}
	c.JSON(http.StatusOK, gin.H{"messages": list})
}
