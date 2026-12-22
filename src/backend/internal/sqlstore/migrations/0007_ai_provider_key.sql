-- +goose Up
-- Clé d'API d'un fournisseur, saisie dans le back-office (FR-042). Jamais en clair : valeur chiffrée AES-256-GCM
-- (« v1: » + nonce + texte chiffré), la clé maître vivant hors de la base (variable AI_KEY_SECRET). Vide : aucune clé.
ALTER TABLE ai_providers ADD COLUMN api_key_sealed TEXT NOT NULL DEFAULT '';

-- +goose Down
-- Aucun retour en arrière.
SELECT 1;
