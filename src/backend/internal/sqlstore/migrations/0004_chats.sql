-- +goose Up
-- Conversations (FR-039) : du texte, séparé du journal comptable. Supprimer une conversation n'efface aucune écriture.
-- Les lignes partent avec leur conversation, et les conversations avec la commerçante (FR-019).
CREATE TABLE chats (
    merchant_id TEXT    NOT NULL REFERENCES merchants (id),
    id          TEXT    NOT NULL,
    title       TEXT    NOT NULL,
    pinned      INTEGER NOT NULL CHECK (pinned IN (0, 1)),
    updated_at  INTEGER NOT NULL,
    PRIMARY KEY (merchant_id, id)
);
CREATE INDEX chats_by_update ON chats (updated_at);

CREATE TABLE chat_lines (
    seq         INTEGER PRIMARY KEY AUTOINCREMENT,
    merchant_id TEXT    NOT NULL,
    chat_id     TEXT    NOT NULL,
    author      TEXT    NOT NULL CHECK (author IN ('merchant', 'assistant')),
    text        TEXT    NOT NULL,
    at          INTEGER NOT NULL,
    FOREIGN KEY (merchant_id, chat_id) REFERENCES chats (merchant_id, id) ON DELETE CASCADE
);
CREATE INDEX chat_lines_by_chat ON chat_lines (merchant_id, chat_id, seq);

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
