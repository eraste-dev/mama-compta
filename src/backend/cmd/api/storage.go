package main

import (
	"log/slog"
	"os"

	"mamancompta/internal/account"
	"mamancompta/internal/activity"
	"mamancompta/internal/aiconfig"
	"mamancompta/internal/chat"
	"mamancompta/internal/conversation"
	"mamancompta/internal/digest"
	"mamancompta/internal/entries"
	"mamancompta/internal/httpapi"
	"mamancompta/internal/profile"
	"mamancompta/internal/sqlstore"
)

// storage regroupe les stockages choisis au démarrage. Un champ nil se comporte comme « en mémoire » :
// le moteur et l'API savent s'en passer.
type storage struct {
	entries  entries.Repository
	consents conversation.Consents
	profiles profile.Repository
	markers  digest.Markers
	registry httpapi.Registry
	accounts account.Repository  // nil sans base : pas de comptes
	chats    chat.Repository     // nil sans base : conversations non conservées (FR-039)
	ai       aiconfig.Repository // nil sans base : configuration d'IA en mémoire, reprise du fichier à chaque démarrage
	activity activity.Repository // nil sans base : logs en mémoire (FR-044)
}

// openStorage choisit le stockage (ADR-006) :
//   - DATABASE_PATH : base SQLite, tout survit au redémarrage et seuls les identifiants délivrés
//     par POST /api/merchants sont reconnus ;
//   - sinon JOURNAL_PATH : le journal seul dans un fichier (ancien mode) ;
//   - sinon tout en mémoire, perdu à l'arrêt.
//
// Un stockage illisible arrête le démarrage plutôt que de repartir d'un journal tronqué.
func openStorage() storage {
	if path := os.Getenv("DATABASE_PATH"); path != "" {
		return openDatabase(path)
	}
	memory := storage{profiles: profile.NewMemory(), markers: digest.NewMemoryMarkers()}
	path := os.Getenv("JOURNAL_PATH")
	if path == "" {
		slog.Warn("journal en mémoire : tout sera perdu à l'arrêt")
		memory.entries = entries.NewMemoryRepository()
		return memory
	}
	repo, err := entries.OpenFileRepository(path)
	if err != nil {
		slog.Error("démarrage impossible", "error", err)
		os.Exit(1)
	}
	slog.Info("journal conservé dans un fichier")
	memory.entries = repo
	return memory
}

func openDatabase(path string) storage {
	store, err := sqlstore.Open(path)
	if err != nil {
		slog.Error("démarrage impossible : base illisible", "error", err)
		os.Exit(1)
	}
	slog.Info("données conservées dans une base SQLite")
	return storage{
		entries: store.Entries(), consents: store.Consents(), profiles: store.Profiles(),
		markers: store.Markers(), registry: store.Registry(), accounts: store.Accounts(), chats: store.Chats(), ai: store.AIConfig(),
		activity: store.Activity(),
	}
}
