package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/export"
	"mamancompta/internal/messages"
	"mamancompta/internal/reporting"
)

// reportPeriods : les périodes que le rapport et l'export acceptent (FR-040, FR-022).
var reportPeriods = map[string]reporting.Period{"": reporting.Month, "month": reporting.Month, "week": reporting.Week}

// productView est une ligne du détail par produit. Margin n'a de sens que si MarginKnown.
type productView struct {
	Label       string `json:"label"`
	Sales       int64  `json:"sales"`
	Purchases   int64  `json:"purchases"`
	Margin      int64  `json:"margin"`
	MarginKnown bool   `json:"marginKnown"`
}

// reportView est la réponse de GET /api/merchants/:id/report.
type reportView struct {
	Period       string        `json:"period"`
	HasData      bool          `json:"hasData"`
	Sales        int64         `json:"sales"`
	Purchases    int64         `json:"purchases"`
	Expenses     int64         `json:"expenses"`
	Result       int64         `json:"result"`
	Products     []productView `json:"products"`
	Observations []string      `json:"observations"`
}

// reportContext lit et contrôle la demande : identifiant, existence, période.
func (config Config) reportContext(c *gin.Context) (id string, period reporting.Period, ok bool) {
	id = c.Param("merchantId")
	period, valid := reportPeriods[c.Query("period")]
	if !merchantIDPattern.MatchString(id) || !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return "", 0, false
	}
	return id, period, config.known(c, id)
}

// getReport retourne le rapport d'activité, la marge par produit et au plus trois observations (FR-040, FR-041).
func (config Config) getReport(c *gin.Context) {
	id, period, ok := config.reportContext(c)
	if !ok {
		return
	}
	books, err := config.Engine.Books(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	now := config.Now()
	report := reporting.BuildReport(books, period, now)
	view := reportView{
		Period: c.DefaultQuery("period", "month"), HasData: report.HasData, Sales: int64(report.Sales),
		Purchases: int64(report.Purchases), Expenses: int64(report.Expenses), Result: int64(report.Result),
		Products: []productView{}, Observations: []string{},
	}
	for _, p := range report.Products {
		view.Products = append(view.Products, productView{p.Label, int64(p.Sales), int64(p.Purchases), int64(p.Margin), p.MarginKnown})
	}
	for _, o := range reporting.Observe(books, report, now) {
		view.Observations = append(view.Observations, messages.Observation(o))
	}
	c.JSON(http.StatusOK, view)
}

// getExportCSV envoie le journal de la période en CSV, sans le garder (FR-022, NFR-005).
func (config Config) getExportCSV(c *gin.Context) {
	id, period, ok := config.reportContext(c)
	if !ok {
		return
	}
	books, err := config.Engine.Books(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="journal.csv"`)
	c.Header("Cache-Control", "no-store")
	if err := export.WriteCSV(c.Writer, books, period, config.Now()); err != nil {
		fail(c, err)
	}
}
