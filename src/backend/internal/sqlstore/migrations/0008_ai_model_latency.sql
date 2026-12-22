-- +goose Up
-- Vitesse de réponse du dernier test réussi, en millisecondes (FR-042). 0 : aucun test valide.
ALTER TABLE ai_models ADD COLUMN tested_latency_ms INTEGER NOT NULL DEFAULT 0;

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
