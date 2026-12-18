-- +goose Up
-- Compte facultatif (FR-037, ADR-006) : aucune donnée personnelle lisible dans cette table.
-- phone_cipher : numéro chiffré ; phone_hash : empreinte à clé secrète ; password_hash : bcrypt du mot de passe poivré.
CREATE TABLE accounts (
    merchant_id   TEXT    PRIMARY KEY REFERENCES merchants (id),
    phone_cipher  BLOB    NOT NULL,
    phone_hash    TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    blocked       INTEGER NOT NULL CHECK (blocked IN (0, 1)),
    created_at    INTEGER NOT NULL
);

-- Essais de connexion et de création : la clé est une empreinte, jamais un numéro ni une adresse.
CREATE TABLE login_attempts (
    seq INTEGER PRIMARY KEY AUTOINCREMENT,
    key TEXT    NOT NULL,
    at  INTEGER NOT NULL
);
CREATE INDEX login_attempts_by_key ON login_attempts (key, at);

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
