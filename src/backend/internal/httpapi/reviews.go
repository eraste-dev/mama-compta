package httpapi

import (
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
)

// reviewIDPattern borne l'identifiant d'un vocal en revue.
var reviewIDPattern = regexp.MustCompile(`^[A-Za-z0-9]{1,64}$`)

// reviewView est ce que le coach voit : le texte entendu, le motif et l'heure. Jamais
// l'identifiant de la commerçante ni un audio (FR-020, NFR-006).
type reviewView struct {
	ID       string    `json:"id"`
	Text     string    `json:"text"`
	Reason   string    `json:"reason"`
	QueuedAt time.Time `json:"queuedAt"`
}

type correctionRequest struct {
	Text string `json:"text" binding:"required,max=500"`
}

// mountReviews ajoute la file de revue au groupe protégé du back-office : seule une
// session valide la voit ou la modifie (FR-016, FR-020, FR-021, NFR-005).
func (config Config) mountReviews(guarded *gin.RouterGroup) {
	if config.Reviews == nil {
		return
	}
	guarded.GET("/reviews", config.listReviews)
	guarded.POST("/reviews/:id/resolve", config.resolveReview)
	guarded.POST("/reviews/:id/reject", config.rejectReview)
}

func (config Config) listReviews(c *gin.Context) {
	views := []reviewView{}
	for _, item := range config.Reviews.Pending() {
		views = append(views, reviewView{
			ID: item.ID, Text: item.Text, Reason: string(item.Reason), QueuedAt: item.QueuedAt,
		})
	}
	c.JSON(http.StatusOK, views)
}

func (config Config) resolveReview(c *gin.Context) {
	id := c.Param("id")
	var body correctionRequest
	if !reviewIDPattern.MatchString(id) || c.ShouldBindJSON(&body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	if refused(c, config.Reviews.Resolve(c.Request.Context(), id, body.Text, c.GetString(actorKey))) {
		return
	}
	config.listReviews(c)
}

func (config Config) rejectReview(c *gin.Context) {
	id := c.Param("id")
	if !reviewIDPattern.MatchString(id) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	if refused(c, config.Reviews.Reject(c.Request.Context(), id, c.GetString(actorKey))) {
		return
	}
	config.listReviews(c)
}
