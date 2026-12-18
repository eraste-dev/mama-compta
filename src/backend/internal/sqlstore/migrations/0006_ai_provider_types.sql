-- +goose Up
-- Modèles de fournisseurs proposés au formulaire du back-office (FR-042). Remplis au démarrage par insertion des
-- types manquants seulement : une correction faite ici n'est jamais écrasée. Aucune clé : api_key_env est un NOM.
CREATE TABLE ai_provider_types (
    id            TEXT    PRIMARY KEY,
    label         TEXT    NOT NULL,
    base_url      TEXT    NOT NULL,
    api_key_env   TEXT    NOT NULL,
    external_data INTEGER NOT NULL CHECK (external_data IN (0, 1)),
    position      INTEGER NOT NULL
);

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
