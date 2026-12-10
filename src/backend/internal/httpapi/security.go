package httpapi

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	maxBodyBytes      = 4 << 10
	maxAudioBytes     = 2 << 20 // environ une minute de vocal
	transcriptionPath = "/api/transcriptions"
)

// audioTypes sont les formats acceptés d'un navigateur.
var audioTypes = map[string]bool{"audio/webm": true, "audio/ogg": true, "audio/mp4": true, "audio/wav": true}

// contentSecurityPolicy n'autorise que ce que l'interface sert elle-même. « unsafe-inline »
// n'est admis que pour les styles : la bibliothèque d'interface les écrit à l'exécution.
const contentSecurityPolicy = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"font-src 'self' data:; media-src 'self' blob:; connect-src 'self'; object-src 'none'; " +
	"base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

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

// securityHeaders ferme les attaques par cadre, devinette de type et fuite d'adresse,
// et ne laisse le micro qu'à l'interface elle-même.
func securityHeaders(c *gin.Context) {
	h := c.Writer.Header()
	h.Set("Content-Security-Policy", contentSecurityPolicy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Permissions-Policy", "microphone=(self), camera=(), geolocation=()")
}

// typedOnly impose une requête que le navigateur ne peut pas envoyer d'un autre site
// sans autorisation CORS, que nous n'accordons pas : JSON, ou audio brut pour un vocal.
func typedOnly(c *gin.Context) {
	if c.Request.Method != http.MethodPost {
		return
	}
	accepted := c.ContentType() == "application/json"
	if c.Request.URL.Path == transcriptionPath {
		accepted = audioTypes[c.ContentType()]
	}
	if !accepted {
		c.AbortWithStatus(http.StatusUnsupportedMediaType)
	}
}

func limitBody(c *gin.Context) {
	limit := int64(maxBodyBytes)
	if c.Request.URL.Path == transcriptionPath {
		limit = maxAudioBytes
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
}
