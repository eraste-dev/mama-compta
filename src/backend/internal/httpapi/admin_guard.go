package httpapi

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
)

const (
	adminCookie = "mc_admin"
	adminPath   = "/api/admin"
	actorKey    = "admin.actor"
)

// requireAdmin refuse toute requête sans session valide et toute écriture venue d'une
// autre origine. Le cookie est SameSite=Strict ; le contrôle d'origine double cette
// protection contre le CSRF (NFR-005). Les réponses ne sont jamais mises en cache.
func (config Config) requireAdmin(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if c.Request.Method == http.MethodPost && !sameOrigin(c.Request) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "origine refusée"})
		return
	}
	token, err := c.Cookie(adminCookie)
	actor, ok := "", false
	if err == nil {
		actor, ok = config.Administration.Actor(token)
	}
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "non authentifié"})
		return
	}
	c.Set(actorKey, actor)
}

// sameOrigin accepte une requête sans en-tête Origin (outil local) ou venant du même hôte.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	address, err := url.Parse(origin)
	return err == nil && address.Host == r.Host
}

func setSessionCookie(c *gin.Context, token string, maxAge int) {
	//nolint:gosec // Secure suit le schéma : le poste local est en HTTP, le pilote sera en HTTPS
	http.SetCookie(c.Writer, &http.Cookie{
		Name: adminCookie, Value: token, Path: adminPath, MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: c.Request.TLS != nil, // vrai dès que le service est derrière HTTPS
	})
}
