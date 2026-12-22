-- +goose Up
-- Configuration des fournisseurs d'IA (FR-042, FR-043). Aucune clé : api_key_env est le NOM d'une variable d'environnement.
CREATE TABLE ai_providers (
    id            TEXT    PRIMARY KEY,
    name          TEXT    NOT NULL UNIQUE,
    type          TEXT    NOT NULL,
    base_url      TEXT    NOT NULL,
    api_key_env   TEXT    NOT NULL,
    external_data INTEGER NOT NULL CHECK (external_data IN (0, 1))
);

-- Un modèle appartient à un fournisseur ; kind dit ce qu'il sait faire (dialogue, vecteurs, voix).
-- tested_at : dernier test réussi depuis la dernière modification, 0 sinon.
CREATE TABLE ai_models (
    id               TEXT    PRIMARY KEY,
    provider_id      TEXT    NOT NULL REFERENCES ai_providers (id) ON DELETE CASCADE,
    name             TEXT    NOT NULL,
    kind             TEXT    NOT NULL CHECK (kind IN ('text', 'embedding', 'speech')),
    reasoning_effort TEXT    NOT NULL,
    tested_at        INTEGER NOT NULL,
    UNIQUE (provider_id, name)
);

-- Liste ordonnée par action : position 0 = utilisé en premier, les suivants prennent le relais.
-- RESTRICT : un modèle qui sert encore ne peut pas disparaître.
CREATE TABLE ai_action_models (
    action   TEXT    NOT NULL,
    position INTEGER NOT NULL,
    model_id TEXT    NOT NULL REFERENCES ai_models (id) ON DELETE RESTRICT,
    PRIMARY KEY (action, position),
    UNIQUE (action, model_id)
);

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
