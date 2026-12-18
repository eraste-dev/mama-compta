package httpapi

import (
	"context"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"mamancompta/internal/aiconfig"
)

// aiIDPattern borne les identifiants et les noms d'action lus dans une adresse.
var aiIDPattern = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

// AIConfig est ce que l'API attend du service de configuration des fournisseurs d'IA (FR-042, FR-043).
//
// Pattern : Port (côté consommateur), satisfait par *aiconfig.Service.
type AIConfig interface {
	View(ctx context.Context) (aiconfig.View, error)
	SaveProvider(ctx context.Context, in aiconfig.ProviderInput, actor string) (string, error)
	DeleteProvider(ctx context.Context, id, actor string) error
	SaveModel(ctx context.Context, in aiconfig.ModelInput, actor string) (string, error)
	DeleteModel(ctx context.Context, id, actor string) error
	Test(ctx context.Context, modelID, actor string) (aiconfig.TestResult, error)
	AvailableModels(ctx context.Context, providerID string) ([]string, error)
	SetChain(ctx context.Context, req aiconfig.ChainRequest, actor string) error
}

var _ AIConfig = (*aiconfig.Service)(nil)

// Les corps reçoivent des noms et des réglages, jamais une clé : aucun champ n'existe pour elle (FR-042).
type aiProviderBody struct {
	Name         string `json:"name" binding:"required,max=40"`
	Type         string `json:"type" binding:"required,max=40"`
	BaseURL      string `json:"baseUrl" binding:"required,max=300"`
	APIKeyEnv    string `json:"apiKeyEnv" binding:"max=64"`
	ExternalData bool   `json:"externalData"`
	// APIKey est en écriture seule : lue ici, jamais renvoyée, jamais journalisée (FR-042, NFR-005).
	APIKey   string `json:"apiKey" binding:"max=512"`
	ClearKey bool   `json:"clearKey"`
}

type aiModelBody struct {
	ProviderID      string `json:"providerId" binding:"max=32"` // lu seulement pour une modification
	Name            string `json:"name" binding:"required,max=64"`
	Kind            string `json:"kind" binding:"required,max=20"`
	ReasoningEffort string `json:"reasoningEffort" binding:"max=10"`
}

type aiChainBody struct {
	ModelIDs            []string `json:"modelIds" binding:"max=20"`
	AcceptsExternalData bool     `json:"acceptsExternalData"`
}

// mountAIAdmin ajoute la configuration des fournisseurs d'IA au back-office. Sans service, ces adresses n'existent pas.
func (config Config) mountAIAdmin(guarded *gin.RouterGroup) {
	if config.AIConfig == nil {
		return
	}
	ai := guarded.Group("/ai")
	ai.GET("", config.aiView)
	ai.POST("/providers", config.aiSaveProvider)
	ai.PUT("/providers/:id", config.aiSaveProvider)
	ai.DELETE("/providers/:id", config.aiDelete(config.deleteProvider))
	ai.POST("/providers/:id/models", config.aiSaveModel)
	ai.GET("/providers/:id/available-models", config.aiAvailableModels)
	ai.PUT("/models/:id", config.aiSaveModel)
	ai.DELETE("/models/:id", config.aiDelete(config.deleteModel))
	ai.POST("/models/:id/test", config.aiTest)
	ai.PUT("/actions/:action", config.aiSetChain)
}

func (config Config) aiView(c *gin.Context) {
	view, err := config.AIConfig.View(c.Request.Context())
	if refused(c, err) {
		return
	}
	c.JSON(http.StatusOK, view)
}

// aiParam lit un identifiant d'adresse ; faux si la réponse « requête invalide » est déjà écrite.
func aiParam(c *gin.Context, name string) (string, bool) {
	value := c.Param(name)
	if value != "" && !aiIDPattern.MatchString(value) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return "", false
	}
	return value, true
}

// aiAvailableModels liste les modèles qu'un fournisseur enregistré annonce (FR-042). Lecture seule, mais elle appelle
// le fournisseur avec sa clé : elle reste derrière la session de l'administrateur.
func (config Config) aiAvailableModels(c *gin.Context) {
	id, ok := aiParam(c, "id")
	if !ok || id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	names, err := config.AIConfig.AvailableModels(c.Request.Context(), id)
	if refused(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"models": names})
}

func (config Config) aiSaveProvider(c *gin.Context) {
	id, ok := aiParam(c, "id")
	var body aiProviderBody
	if !ok || c.ShouldBindJSON(&body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	saved, err := config.AIConfig.SaveProvider(c.Request.Context(), aiconfig.ProviderInput{ID: id, Name: body.Name,
		Type: body.Type, BaseURL: body.BaseURL, APIKeyEnv: body.APIKeyEnv, ExternalData: body.ExternalData, APIKey: body.APIKey, ClearKey: body.ClearKey},
		c.GetString(actorKey))
	if refused(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": saved})
}

func (config Config) aiSaveModel(c *gin.Context) {
	id, ok := aiParam(c, "id")
	var body aiModelBody
	if !ok || c.ShouldBindJSON(&body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	input := aiconfig.ModelInput{Name: body.Name, Kind: aiconfig.Kind(body.Kind), ReasoningEffort: body.ReasoningEffort}
	if c.FullPath() == "/api/admin/ai/providers/:id/models" {
		input.ProviderID = id // création : l'adresse désigne le fournisseur
	} else {
		input.ID, input.ProviderID = id, body.ProviderID // modification : l'adresse désigne le modèle
		if !aiIDPattern.MatchString(input.ProviderID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
			return
		}
	}
	saved, err := config.AIConfig.SaveModel(c.Request.Context(), input, c.GetString(actorKey))
	if refused(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": saved})
}

func (config Config) deleteProvider(c *gin.Context, id string) error {
	return config.AIConfig.DeleteProvider(c.Request.Context(), id, c.GetString(actorKey))
}

func (config Config) deleteModel(c *gin.Context, id string) error {
	return config.AIConfig.DeleteModel(c.Request.Context(), id, c.GetString(actorKey))
}

// aiDelete adapte une suppression à une route.
func (config Config) aiDelete(remove func(*gin.Context, string) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := aiParam(c, "id")
		if !ok {
			return
		}
		if refused(c, remove(c, id)) {
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (config Config) aiTest(c *gin.Context) {
	id, ok := aiParam(c, "id")
	if !ok {
		return
	}
	result, err := config.AIConfig.Test(c.Request.Context(), id, c.GetString(actorKey))
	if refused(c, err) {
		return
	}
	c.JSON(http.StatusOK, result)
}

func (config Config) aiSetChain(c *gin.Context) {
	action, ok := aiParam(c, "action")
	var body aiChainBody
	if !ok || c.ShouldBindJSON(&body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
		return
	}
	for _, id := range body.ModelIDs {
		if !aiIDPattern.MatchString(id) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "requête invalide"})
			return
		}
	}
	err := config.AIConfig.SetChain(c.Request.Context(), aiconfig.ChainRequest{Action: aiconfig.Action(action),
		ModelIDs: body.ModelIDs, AcceptsExternalData: body.AcceptsExternalData}, c.GetString(actorKey))
	if refused(c, err) {
		return
	}
	view, err := config.AIConfig.View(c.Request.Context())
	if refused(c, err) {
		return
	}
	c.JSON(http.StatusOK, view)
}
