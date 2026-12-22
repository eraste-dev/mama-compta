-- +goose Up
-- Journal en ajout seul (ADR-006). Montants en entiers de FCFA, dates en nanosecondes UTC
-- (0 = non dite). Types portables : le même schéma sert PostgreSQL au pilote.

CREATE TABLE merchants (
    id         TEXT PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 64),
    created_at INTEGER NOT NULL
);

CREATE TABLE entries (
    seq          INTEGER PRIMARY KEY AUTOINCREMENT,
    id           TEXT    NOT NULL UNIQUE,
    merchant_id  TEXT    NOT NULL REFERENCES merchants (id),
    kind         INTEGER NOT NULL CHECK (kind BETWEEN 1 AND 5),
    amount       INTEGER NOT NULL CHECK (amount >= 0),
    label        TEXT    NOT NULL DEFAULT '',
    source_id    TEXT    NOT NULL DEFAULT '',
    author       TEXT    NOT NULL DEFAULT '',
    occurred_on  INTEGER NOT NULL DEFAULT 0,
    recorded_at  INTEGER NOT NULL,
    estimated    INTEGER NOT NULL DEFAULT 0 CHECK (estimated IN (0, 1)),
    payment      INTEGER NOT NULL DEFAULT 0 CHECK (payment IN (0, 1)),
    counterparty TEXT    NOT NULL DEFAULT '',
    replaces     TEXT    NOT NULL DEFAULT '',
    cancelled    INTEGER NOT NULL DEFAULT 0 CHECK (cancelled IN (0, 1))
);
CREATE INDEX entries_by_merchant ON entries (merchant_id, seq);
-- Un même message ne produit qu'une écriture ; les lignes sans message d'origine n'y sont pas soumises.
CREATE UNIQUE INDEX entries_by_source ON entries (merchant_id, source_id) WHERE source_id <> '';

CREATE TABLE settlements (
    seq         INTEGER PRIMARY KEY AUTOINCREMENT,
    id          TEXT    NOT NULL UNIQUE,
    merchant_id TEXT    NOT NULL REFERENCES merchants (id),
    entry_id    TEXT    NOT NULL REFERENCES entries (id),
    amount      INTEGER NOT NULL CHECK (amount >= 0),
    occurred_on INTEGER NOT NULL DEFAULT 0,
    recorded_at INTEGER NOT NULL,
    author      TEXT    NOT NULL DEFAULT '',
    source_id   TEXT    NOT NULL DEFAULT '',
    replaces    TEXT    NOT NULL DEFAULT '',
    cancelled   INTEGER NOT NULL DEFAULT 0 CHECK (cancelled IN (0, 1))
);
CREATE INDEX settlements_by_merchant ON settlements (merchant_id, seq);
CREATE UNIQUE INDEX settlements_by_source ON settlements (merchant_id, source_id) WHERE source_id <> '';

-- Marque une commerçante en cours d'effacement (FR-019) : c'est la seule porte qui laisse
-- supprimer des lignes. Sur SQLite ce garde-fou reste contournable par qui ouvre le fichier ;
-- PostgreSQL le remplace par un rôle distinct (ADR-006, garantie 6).
CREATE TABLE erase_guard (
    merchant_id TEXT PRIMARY KEY
);

-- +goose StatementBegin
CREATE TRIGGER entries_append_only_update BEFORE UPDATE ON entries
BEGIN SELECT RAISE(ABORT, 'journal en ajout seul'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER entries_append_only_delete BEFORE DELETE ON entries
WHEN NOT EXISTS (SELECT 1 FROM erase_guard WHERE merchant_id = OLD.merchant_id)
BEGIN SELECT RAISE(ABORT, 'journal en ajout seul'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER settlements_append_only_update BEFORE UPDATE ON settlements
BEGIN SELECT RAISE(ABORT, 'journal en ajout seul'); END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER settlements_append_only_delete BEFORE DELETE ON settlements
WHEN NOT EXISTS (SELECT 1 FROM erase_guard WHERE merchant_id = OLD.merchant_id)
BEGIN SELECT RAISE(ABORT, 'journal en ajout seul'); END;
-- +goose StatementEnd

-- +goose Down
-- Aucun retour en arrière : un journal comptable ne se démonte pas.
SELECT 1;
