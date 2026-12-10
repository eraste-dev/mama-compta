package httpapi

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 4 << 10

var localHosts = map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true}

// localHostOnly bloque le « DNS rebinding » : un nom étranger pointant sur le poste.
func localHostOnly(c *gin.Context) {
	host, _, err := net.SplitHostPort(c.Request.Host)
	if err != nil {
		host = c.Request.Host
	}
	if !localHosts[host] {
		c.AbortWithStatus(http.StatusForbidden)
	}
}

// jsonOnly impose une requête que le navigateur ne peut pas envoyer d'un autre site
// sans autorisation CORS, que nous n'accordons pas.
func jsonOnly(c *gin.Context) {
	if c.Request.Method == http.MethodPost && c.ContentType() != "application/json" {
		c.AbortWithStatus(http.StatusUnsupportedMediaType)
	}
}

func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
}
