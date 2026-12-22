package httpapi

import (
	"net/http"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/activity"
)

// providerFilter borne le nom d'un fournisseur reçu en paramètre.
var providerFilter = regexp.MustCompile(`^[\p{L}\p{N} ._\-]{1,64}$`)

var (
	knownActions = map[activity.Action]bool{
		activity.Understanding: true, activity.Chat: true, activity.Help: true, activity.Transcription: true, activity.Test: true,
	}
	knownResults = map[activity.Result]bool{
		activity.OK: true, activity.Failed: true, activity.Timeout: true, activity.BadFormat: true, activity.Canceled: true,
	}
)

// activityView est la réponse de GET /api/admin/activity : les traces filtrées.
type activityView struct {
	Events []activity.Event `json:"events"`
}

// mountActivity ajoute l'logs au groupe protégé du back-office (FR-044). Aucune trace ne porte de phrase.
func (config Config) mountActivity(guarded *gin.RouterGroup) {
	if config.Activity == nil {
		return
	}
	guarded.GET("/activity", config.getActivity)
	guarded.DELETE("/activity", config.clearActivity)
}

// clearActivity vide les logs d'appels à l'IA. Le journal d'audit des modifications, lui, ne se vide jamais.
func (config Config) clearActivity(c *gin.Context) {
	if err := config.Activity.Clear(c.Request.Context(), c.GetString(actorKey)); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// filterOf lit et valide les paramètres ; faux si l'un est inconnu (jamais transmis tel quel au stockage).
func filterOf(c *gin.Context) (activity.Filter, bool) {
	filter := activity.Filter{
		Action: activity.Action(c.Query("action")), Provider: c.Query("provider"), Result: activity.Result(c.Query("result")),
	}
	valid := (filter.Action == "" || knownActions[filter.Action]) &&
		(filter.Result == "" || knownResults[filter.Result]) &&
		(filter.Provider == "" || providerFilter.MatchString(filter.Provider))
	if raw := c.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		valid = valid && err == nil && limit > 0
		filter.Limit = limit
	}
	return filter, valid
}

func (config Config) getActivity(c *gin.Context) {
	filter, ok := filterOf(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	events, err := config.Activity.Recent(c.Request.Context(), filter)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, activityView{Events: nonNil(events)})
}

// nonNil : une liste vide se lit « [] », jamais « null ».
func nonNil(events []activity.Event) []activity.Event {
	if events == nil {
		return []activity.Event{}
	}
	return events
}
