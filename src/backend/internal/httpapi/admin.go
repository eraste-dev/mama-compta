package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/admin"
	"mamancompta/internal/review"
)

const sessionSeconds = 8 * 60 * 60 // le cookie vit plus que l'inactivité tolérée, qui reste la limite réelle

// namePattern limite rôle et fournisseur aux noms du fichier de configuration.
var namePattern = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

type loginRequest struct {
	Username string `json:"username" binding:"required,max=64"`
	Password string `json:"password" binding:"required,max=72"` // bcrypt ignore le reste
}

type providerRequest struct {
	Role                string `json:"role" binding:"required"`
	Name                string `json:"name" binding:"required"`
	AcceptsExternalData bool   `json:"acceptsExternalData"`
}

// refusals traduit les refus du back-office en code HTTP et en code lisible par l'interface.
var refusals = []struct {
	err    error
	status int
	code   string
}{
	{admin.ErrUnknownProvider, http.StatusNotFound, "unknown_provider"},
	{admin.ErrKeyMissing, http.StatusConflict, "key_missing"},
	{admin.ErrNotTested, http.StatusConflict, "not_tested"},
	{admin.ErrConsentRequired, http.StatusConflict, "consent_required"},
	{review.ErrNotFound, http.StatusNotFound, "not_found"},
	{review.ErrAlreadyDone, http.StatusConflict, "already_done"},
	{review.ErrInvalidText, http.StatusBadRequest, "invalid_text"},
}

// mountAdmin ajoute les routes du back-office. Sans administration configurée, elles
// n'existent pas : l'adresse répond 404.
func (config Config) mountAdmin(router *gin.Engine) {
	if config.Administration == nil {
		return
	}
	group := router.Group(adminPath)
	group.POST("/login", config.login)
	guarded := group.Group("", config.requireAdmin)
	guarded.GET("/session", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"actor": c.GetString(actorKey)})
	})
	guarded.POST("/logout", config.logout)
	guarded.GET("/providers", func(c *gin.Context) {
		c.JSON(http.StatusOK, config.Administration.Providers())
	})
	guarded.POST("/providers/test", config.testProvider)
	guarded.POST("/providers/activate", config.activateProvider)
	guarded.GET("/events", func(c *gin.Context) {
		c.JSON(http.StatusOK, config.Administration.Events())
	})
	config.mountReviews(guarded)
	config.mountAccountAdmin(guarded)
}

func (config Config) login(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var body loginRequest
	if c.ShouldBindJSON(&body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	token, err := config.Administration.Login(body.Username, body.Password)
	switch {
	case errors.Is(err, admin.ErrBadCredentials):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "identifiant ou mot de passe incorrect"})
	case errors.Is(err, admin.ErrLocked):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "connexion bloquée, réessayez plus tard"})
	case err != nil:
		fail(c, err)
	default:
		setSessionCookie(c, token, sessionSeconds)
		c.JSON(http.StatusOK, gin.H{"actor": body.Username})
	}
}

func (config Config) logout(c *gin.Context) {
	token, _ := c.Cookie(adminCookie)
	if err := config.Administration.Logout(token); err != nil {
		slog.Error("déconnexion non journalisée", "error", err)
	}
	setSessionCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// bindProvider lit et valide un nom de rôle et de fournisseur.
func bindProvider(c *gin.Context) (providerRequest, bool) {
	var body providerRequest
	invalid := c.ShouldBindJSON(&body) != nil ||
		!namePattern.MatchString(body.Role) || !namePattern.MatchString(body.Name)
	if invalid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return body, false
	}
	return body, true
}

func (config Config) testProvider(c *gin.Context) {
	body, ok := bindProvider(c)
	if !ok {
		return
	}
	actor := c.GetString(actorKey)
	result, err := config.Administration.Test(c.Request.Context(), body.Role, body.Name, actor)
	if refused(c, err) {
		return
	}
	c.JSON(http.StatusOK, result)
}

func (config Config) activateProvider(c *gin.Context) {
	body, ok := bindProvider(c)
	if !ok {
		return
	}
	req := admin.Activation{Role: body.Role, Name: body.Name, AcceptsExternalData: body.AcceptsExternalData}
	if refused(c, config.Administration.Activate(c.Request.Context(), req, c.GetString(actorKey))) {
		return
	}
	c.JSON(http.StatusOK, config.Administration.Providers())
}

// refused répond à une erreur du back-office ; faux si err est nil.
func refused(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	for _, r := range refusals {
		if errors.Is(err, r.err) {
			c.JSON(r.status, gin.H{"error": r.code})
			return true
		}
	}
	fail(c, err)
	return true
}
