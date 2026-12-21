-- +goose Up
-- Logs (FR-044) : une ligne par appel à un modèle, des métadonnées seulement. Aucune colonne pour une
-- phrase, une réponse, une clé ni un identifiant de commerçante : la table ne peut pas les garder. Ajout seul,
-- purgée au bout de 30 jours.
CREATE TABLE ai_activity (
    seq         INTEGER PRIMARY KEY AUTOINCREMENT,
    at          INTEGER NOT NULL,
    action      TEXT    NOT NULL,
    provider    TEXT    NOT NULL,
    model       TEXT    NOT NULL,
    rank        INTEGER NOT NULL,
    duration_ms INTEGER NOT NULL,
    result      TEXT    NOT NULL CHECK (result IN ('ok', 'failed', 'timeout', 'bad_format', 'canceled')),
    intent      TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX ai_activity_by_time ON ai_activity (at);
CREATE INDEX ai_activity_by_filter ON ai_activity (action, result, at);

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
