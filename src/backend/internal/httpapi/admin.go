package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/admin"
	"mamancompta/internal/aiconfig"
	"mamancompta/internal/review"
)

const sessionSeconds = 8 * 60 * 60 // le cookie vit plus que l'inactivité tolérée, qui reste la limite réelle

type loginRequest struct {
	Username string `json:"username" binding:"required,max=64"`
	Password string `json:"password" binding:"required,max=72"` // bcrypt ignore le reste
}

// refusals traduit les refus du back-office en code HTTP et en code lisible par l'interface.
var refusals = []struct {
	err    error
	status int
	code   string
}{
	{aiconfig.ErrUnknownProvider, http.StatusNotFound, "unknown_provider"},
	{aiconfig.ErrUnknownModel, http.StatusNotFound, "unknown_model"},
	{aiconfig.ErrUnknownAction, http.StatusNotFound, "unknown_action"},
	{aiconfig.ErrInvalidName, http.StatusBadRequest, "invalid_name"},
	{aiconfig.ErrInvalidAddress, http.StatusBadRequest, "invalid_address"},
	{aiconfig.ErrInvalidSetting, http.StatusBadRequest, "invalid_setting"},
	{aiconfig.ErrKeyMissing, http.StatusConflict, "key_missing"},
	{aiconfig.ErrNotTested, http.StatusConflict, "not_tested"},
	{aiconfig.ErrConsentRequired, http.StatusConflict, "consent_required"},
	{aiconfig.ErrLocalOnly, http.StatusConflict, "local_only"},
	{aiconfig.ErrWrongKind, http.StatusConflict, "wrong_kind"},
	{aiconfig.ErrInUse, http.StatusConflict, "in_use"},
	{aiconfig.ErrDuplicate, http.StatusConflict, "duplicate"},
	{aiconfig.ErrNoProbe, http.StatusNotImplemented, "no_probe"},
	{aiconfig.ErrKeyStorageOff, http.StatusConflict, "key_storage_off"},
	{aiconfig.ErrNoList, http.StatusNotImplemented, "no_list"},
	{aiconfig.ErrUnreachable, http.StatusBadGateway, "unreachable"},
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
	guarded.GET("/events", func(c *gin.Context) {
		c.JSON(http.StatusOK, config.Administration.Events())
	})
	config.mountAIAdmin(guarded)
	config.mountReviews(guarded)
	config.mountActivity(guarded)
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
