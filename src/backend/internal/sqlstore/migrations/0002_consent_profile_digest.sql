-- +goose Up
-- Consentement, profil et marqueurs d'envoi : ils survivent au redémarrage (ADR-006, étape 5).

-- Ajout seul : le consentement actif est le dernier ; un retrait serait une nouvelle ligne.
CREATE TABLE consents (
    seq          INTEGER PRIMARY KEY AUTOINCREMENT,
    merchant_id  TEXT    NOT NULL REFERENCES merchants (id),
    given_at     INTEGER NOT NULL,
    text_version TEXT    NOT NULL,
    message_id   TEXT    NOT NULL
);
CREATE INDEX consents_by_merchant ON consents (merchant_id, seq);

-- +goose StatementBegin
CREATE TRIGGER consents_append_only_update BEFORE UPDATE ON consents
BEGIN SELECT RAISE(ABORT, 'consentement en ajout seul'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER consents_append_only_delete BEFORE DELETE ON consents
WHEN NOT EXISTS (SELECT 1 FROM erase_guard WHERE merchant_id = OLD.merchant_id)
BEGIN SELECT RAISE(ABORT, 'consentement en ajout seul'); END;
-- +goose StatementEnd

-- Choix de la commerçante : modifiables (bilan du soir, heure). Aucune donnée comptable.
CREATE TABLE profiles (
    merchant_id    TEXT    PRIMARY KEY REFERENCES merchants (id),
    digest_enabled INTEGER NOT NULL CHECK (digest_enabled IN (0, 1)),
    digest_hour    INTEGER NOT NULL CHECK (digest_hour BETWEEN 0 AND 23)
);

-- Un bilan par commerçante et par jour : la clé unique réserve le jour avant l'envoi (D5).
CREATE TABLE daily_digests (
    merchant_id TEXT    NOT NULL REFERENCES merchants (id),
    day         INTEGER NOT NULL,
    status      TEXT    NOT NULL CHECK (status IN ('sending', 'sent', 'failed')),
    attempts    INTEGER NOT NULL CHECK (attempts >= 0),
    updated_at  INTEGER NOT NULL,
    PRIMARY KEY (merchant_id, day)
);

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
