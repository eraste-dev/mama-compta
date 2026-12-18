package httpapi

import (
	"crypto/rand"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// postMerchant délivre un identifiant de commerçante aléatoire (130 bits), sans compte : c'est
// la seule clé d'accès aux données de cette personne, gardée par son navigateur (ADR-006).
func (config Config) postMerchant(c *gin.Context) {
	id := strings.ToLower(rand.Text())
	if config.Registry != nil {
		issued, err := config.Registry.Issue(c.Request.Context())
		if err != nil {
			fail(c, err)
			return
		}
		id = issued
	}
	c.JSON(http.StatusCreated, gin.H{"merchantId": id})
}

// known dit si l'identifiant est reconnu ; sinon la réponse 404 est déjà écrite. Un inconnu et un
// identifiant mal deviné reçoivent la même réponse : rien n'indique qu'une commerçante existe.
func (config Config) known(c *gin.Context, id string) bool {
	if config.Registry == nil {
		return true
	}
	exists, err := config.Registry.Exists(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return false
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "commerçante inconnue"})
	}
	return exists
}
