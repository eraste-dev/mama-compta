-- +goose Up
-- Date d'ajout d'un modèle (FR-042), pour afficher les plus récents d'abord. 0 : modèle antérieur à cette colonne.
ALTER TABLE ai_models ADD COLUMN created_at INTEGER NOT NULL DEFAULT 0;

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
