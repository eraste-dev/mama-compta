package sqlstore

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/glebarez/sqlite"
	"github.com/pressly/goose/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Store est la connexion à la base. Un seul écrivain à la fois : l'API, le planificateur et le
// back-office vivent dans le même processus.
type Store struct {
	db  *gorm.DB
	raw *sql.DB
}

// Open ouvre (ou crée) la base SQLite du chemin donné et applique les migrations.
//
// Pourquoi ces réglages : les clés étrangères sont désactivées par défaut dans SQLite, donc
// forcées à chaque connexion ; le journal de retour en arrière (et non WAL) car WAL ne tient pas
// sur un dossier partagé avec Docker Desktop ; une connexion unique pour sérialiser les écritures.
// Le journal des requêtes de GORM est coupé : il contiendrait des montants et des noms.
//
// Erreurs : chemin vide, base illisible, migration impossible.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("chemin de base vide")
	}
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(DELETE)" +
		"&_pragma=synchronous(FULL)&_pragma=busy_timeout(5000)"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return nil, fmt.Errorf("ouverture de la base : %w", err)
	}
	raw, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("connexion à la base : %w", err)
	}
	raw.SetMaxOpenConns(1)
	store := &Store{db: db, raw: raw}
	if err := store.migrate(context.Background()); err != nil {
		_ = raw.Close()
		return nil, err
	}
	return store, nil
}

// migrate applique les migrations versionnées du dépôt, jamais AutoMigrate (ADR-006).
func (s *Store) migrate(ctx context.Context) error {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("migrations : %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, s.raw, files)
	if err != nil {
		return fmt.Errorf("migrations : %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("application des migrations : %w", err)
	}
	return nil
}

// Close ferme la base.
func (s *Store) Close() error { return s.raw.Close() }
