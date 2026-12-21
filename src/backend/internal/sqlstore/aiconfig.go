package sqlstore

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"mamancompta/internal/aiconfig"
)

// AIConfig conserve les fournisseurs, les modèles et la liste de chaque action (FR-042, FR-043).
//
// Pattern : Repository, Adapter du port aiconfig.Repository.
type AIConfig struct{ db *gorm.DB }

var _ aiconfig.Repository = (*AIConfig)(nil)

// AIConfig retourne le stockage de la configuration d'IA de cette base.
func (s *Store) AIConfig() *AIConfig { return &AIConfig{db: s.db} }

// Providers voir aiconfig.Repository.
func (r *AIConfig) Providers(ctx context.Context) ([]aiconfig.Provider, error) {
	var rows []aiProviderRow
	err := r.db.WithContext(ctx).Order("name").Find(&rows).Error
	out := make([]aiconfig.Provider, 0, len(rows))
	for _, row := range rows {
		out = append(out, aiconfig.Provider{ID: row.ID, Name: row.Name, Type: row.Type, BaseURL: row.BaseURL,
			APIKeyEnv: row.APIKeyEnv, ExternalData: row.ExternalData, KeySealed: row.KeySealed})
	}
	return out, err
}

// SaveProvider voir aiconfig.Repository : création ou mise à jour.
func (r *AIConfig) SaveProvider(ctx context.Context, p aiconfig.Provider) error {
	row := aiProviderRow{ID: p.ID, Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, APIKeyEnv: p.APIKeyEnv, ExternalData: p.ExternalData}
	// La clé scellée n'est pas dans les colonnes mises à jour : une modification ne l'efface jamais.
	update := clause.AssignmentColumns([]string{"name", "type", "base_url", "api_key_env", "external_data"})
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoUpdates: update}).Create(&row).Error
}

// SetProviderKey voir aiconfig.Repository : « » retire la clé.
func (r *AIConfig) SetProviderKey(ctx context.Context, providerID, sealed string) error {
	result := r.db.WithContext(ctx).Model(&aiProviderRow{}).Where("id = ?", providerID).Update("api_key_sealed", sealed)
	if result.Error == nil && result.RowsAffected == 0 {
		return aiconfig.ErrUnknownProvider
	}
	return result.Error
}

// DeleteProvider voir aiconfig.Repository ; ses modèles partent avec lui (ON DELETE CASCADE).
func (r *AIConfig) DeleteProvider(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&aiProviderRow{}).Error
}

// ProviderTypes voir aiconfig.Repository.
func (r *AIConfig) ProviderTypes(ctx context.Context) ([]aiconfig.ProviderType, error) {
	var rows []aiProviderTypeRow
	err := r.db.WithContext(ctx).Order("position").Find(&rows).Error
	out := make([]aiconfig.ProviderType, 0, len(rows))
	for _, row := range rows {
		out = append(out, aiconfig.ProviderType{ID: row.ID, Label: row.Label, BaseURL: row.BaseURL,
			APIKeyEnv: row.APIKeyEnv, ExternalData: row.ExternalData, Position: row.Position})
	}
	return out, err
}

// AddMissingProviderTypes voir aiconfig.Repository : DO NOTHING si l'identifiant existe, jamais de mise à jour.
func (r *AIConfig) AddMissingProviderTypes(ctx context.Context, types []aiconfig.ProviderType) error {
	for _, t := range types {
		row := aiProviderTypeRow{ID: t.ID, Label: t.Label, BaseURL: t.BaseURL, APIKeyEnv: t.APIKeyEnv,
			ExternalData: t.ExternalData, Position: t.Position}
		if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

// Models voir aiconfig.Repository.
func (r *AIConfig) Models(ctx context.Context) ([]aiconfig.Model, error) {
	var rows []aiModelRow
	err := r.db.WithContext(ctx).Order("name").Find(&rows).Error
	out := make([]aiconfig.Model, 0, len(rows))
	for _, row := range rows {
		out = append(out, aiconfig.Model{ID: row.ID, ProviderID: row.ProviderID, Name: row.Name,
			Kind: aiconfig.Kind(row.Kind), ReasoningEffort: row.ReasoningEffort, TestedAt: instant(row.TestedAt), LatencyMs: row.TestedLatencyMs,
			CreatedAt: instant(row.CreatedAt)})
	}
	return out, err
}

// SaveModel voir aiconfig.Repository : création ou mise à jour.
func (r *AIConfig) SaveModel(ctx context.Context, m aiconfig.Model) error {
	row := aiModelRow{ID: m.ID, ProviderID: m.ProviderID, Name: m.Name, Kind: string(m.Kind),
		ReasoningEffort: m.ReasoningEffort, TestedAt: nanos(m.TestedAt), TestedLatencyMs: m.LatencyMs,
		CreatedAt: nanos(m.CreatedAt)}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error
}

// DeleteModel voir aiconfig.Repository ; refusé par la base s'il est dans une liste (RESTRICT).
func (r *AIConfig) DeleteModel(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&aiModelRow{}).Error
}

// MarkTested voir aiconfig.Repository.
func (r *AIConfig) MarkTested(ctx context.Context, modelID string, at time.Time, latencyMs int64) error {
	return r.db.WithContext(ctx).Model(&aiModelRow{}).Where("id = ?", modelID).
		Updates(map[string]any{"tested_at": nanos(at), "tested_latency_ms": latencyMs}).Error
}

// ResetTests voir aiconfig.Repository.
func (r *AIConfig) ResetTests(ctx context.Context, providerID string) error {
	query := r.db.WithContext(ctx).Model(&aiModelRow{})
	if providerID != "" {
		query = query.Where("provider_id = ?", providerID)
	} else {
		query = query.Where("1 = 1")
	}
	return query.Update("tested_at", 0).Error
}

// Chain voir aiconfig.Repository.
func (r *AIConfig) Chain(ctx context.Context, action aiconfig.Action) ([]string, error) {
	var rows []aiChainRow
	err := r.db.WithContext(ctx).Where("action = ?", string(action)).Order("position").Find(&rows).Error
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ModelID)
	}
	return ids, err
}

// SetChain voir aiconfig.Repository : remplace toute la liste dans une transaction.
func (r *AIConfig) SetChain(ctx context.Context, action aiconfig.Action, modelIDs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("action = ?", string(action)).Delete(&aiChainRow{}).Error; err != nil {
			return err
		}
		for position, id := range modelIDs {
			if err := tx.Create(&aiChainRow{Action: string(action), Position: position, ModelID: id}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
