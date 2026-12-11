// Package httpapi expose l'application en HTTP. Aucune règle métier ici.
//
// L'API n'a pas d'authentification : elle ne doit être joignable que depuis le poste.
package httpapi

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// adminPagePath est l'adresse de la page du back-office. Volontairement pas « /admin » :
// l'adresse évidente invite aux essais. La vraie protection reste la connexion (FR-030).
const adminPagePath = "/gestion-mc"

// NewRouter construit les routes. Le journal d'accès de Gin est écarté : il écrit
// l'adresse des appelants et les identifiants.
func NewRouter(config Config) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery(), securityHeaders, localHostOnly, typedOnly, limitBody)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.POST("/api/messages", config.postMessage)
	router.POST(transcriptionPath, config.postTranscription)
	router.GET("/api/merchants/:merchantId/journal", config.getJournal)
	router.GET("/api/merchants/:merchantId/outbox", config.getOutbox)
	config.mountAdmin(router)
	if config.StaticDir != "" {
		router.StaticFile("/", filepath.Join(config.StaticDir, "index.html"))
		router.StaticFile(adminPagePath, filepath.Join(config.StaticDir, "admin.html"))
		router.Static("/assets", filepath.Join(config.StaticDir, "assets"))
	}
	return router
}
