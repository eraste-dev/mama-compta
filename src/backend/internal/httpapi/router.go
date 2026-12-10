// Package httpapi expose l'application en HTTP. Aucune règle métier ici.
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter construit les routes. Seule /health existe tant que les cas d'usage manquent.
// Le journal d'accès de Gin est écarté : il écrit l'adresse des appelants.
func NewRouter() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return router
}
