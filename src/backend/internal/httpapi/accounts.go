package httpapi

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/account"
)

// refPattern borne la référence opaque d'un compte dans une adresse du back-office.
var refPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

// accountRefusals traduit les refus du service de comptes en code HTTP et en code court pour l'interface.
// Aucune réponse ne dit si un numéro a un compte, sauf à la création (ErrTaken), où l'interface doit l'expliquer.
var accountRefusals = []struct {
	err    error
	status int
	code   string
}{
	{account.ErrInvalidPhone, http.StatusBadRequest, "invalid_phone"},
	{account.ErrWeakPassword, http.StatusBadRequest, "weak_password"},
	{account.ErrTaken, http.StatusConflict, "taken"},
	{account.ErrHasAccount, http.StatusConflict, "has_account"},
	{account.ErrBadCredentials, http.StatusUnauthorized, "bad_credentials"},
	{account.ErrLocked, http.StatusTooManyRequests, "locked"},
	{account.ErrBlocked, http.StatusForbidden, "blocked"},
	{account.ErrNotFound, http.StatusNotFound, "not_found"},
}

type registerRequest struct {
	MerchantID string `json:"merchantId" binding:"required,max=32"`
	Phone      string `json:"phone" binding:"required,max=32"`
	Password   string `json:"password" binding:"required,max=128"`
}

type accountLoginRequest struct {
	Phone    string `json:"phone" binding:"required,max=32"`
	Password string `json:"password" binding:"required,max=128"`
}

type accountView struct {
	Ref       string `json:"ref"`
	PhoneHint string `json:"phoneHint"`
	CreatedAt string `json:"createdAt"`
	Blocked   bool   `json:"blocked"`
}

// mountAccounts ajoute la création de compte et la connexion (FR-037). Sans service, ces adresses n'existent pas.
func (config Config) mountAccounts(router *gin.Engine) {
	if config.Accounts == nil {
		return
	}
	router.POST("/api/accounts", config.postAccount)
	router.POST("/api/accounts/login", config.postAccountLogin)
}

// mountAccountAdmin ajoute la liste et le blocage des comptes au back-office (FR-038).
func (config Config) mountAccountAdmin(guarded *gin.RouterGroup) {
	if config.Accounts == nil {
		return
	}
	guarded.GET("/accounts", config.listAccounts)
	guarded.POST("/accounts/:ref/block", config.blockAccount(true))
	guarded.POST("/accounts/:ref/unblock", config.blockAccount(false))
}

func (config Config) postAccount(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var body registerRequest
	if c.ShouldBindJSON(&body) != nil || !merchantIDPattern.MatchString(body.MerchantID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	if !config.known(c, body.MerchantID) {
		return
	}
	err := config.Accounts.Register(c.Request.Context(), account.Registration{
		MerchantID: body.MerchantID, Phone: body.Phone, Password: body.Password, Source: c.ClientIP(),
	})
	if accountRefused(c, err) {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

func (config Config) postAccountLogin(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var body accountLoginRequest
	if c.ShouldBindJSON(&body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	id, err := config.Accounts.Login(c.Request.Context(), account.Credentials{
		Phone: body.Phone, Password: body.Password, Source: c.ClientIP(),
	})
	if accountRefused(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"merchantId": id})
}

func (config Config) listAccounts(c *gin.Context) {
	views, err := config.Accounts.List(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]accountView, 0, len(views))
	for _, v := range views {
		out = append(out, accountView{
			Ref: v.Ref, PhoneHint: v.PhoneHint, CreatedAt: v.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"), Blocked: v.Blocked,
		})
	}
	c.JSON(http.StatusOK, out)
}

func (config Config) blockAccount(blocked bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ref := c.Param("ref")
		if !refPattern.MatchString(ref) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
			return
		}
		err := config.Accounts.Block(c.Request.Context(), ref, blocked, c.GetString(actorKey))
		if accountRefused(c, err) {
			return
		}
		config.listAccounts(c)
	}
}

// accountRefused répond à une erreur du service de comptes ; faux si err est nil.
func accountRefused(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	for _, r := range accountRefusals {
		if errors.Is(err, r.err) {
			c.JSON(r.status, gin.H{"error": r.code})
			return true
		}
	}
	fail(c, err)
	return true
}
