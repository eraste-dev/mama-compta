// Commande api : démarre le serveur HTTP de Maman Compta.
package main

import (
	"cmp"
	"crypto/rand"
	"log/slog"
	"net/http"
	"os"
	"time"

	"mamancompta/internal/config"
	"mamancompta/internal/conversation"
	"mamancompta/internal/entries"
	"mamancompta/internal/httpapi"
	"mamancompta/internal/speech"
	"mamancompta/internal/understanding"
)

// Délais bornés pour qu'un client lent ne bloque pas le serveur.
const (
	headerTimeout = 5 * time.Second
	ioTimeout     = 30 * time.Second
)

// main assemble les dépendances (point d'assemblage unique) et écoute sur HTTP_ADDR,
// par défaut la seule boucle locale. STATIC_DIR désigne l'interface compilée.
func main() {
	server := &http.Server{
		Addr:              cmp.Or(os.Getenv("HTTP_ADDR"), "127.0.0.1:8080"),
		Handler:           httpapi.NewRouter(routerConfig(loadConfig())),
		ReadHeaderTimeout: headerTimeout,
		ReadTimeout:       ioTimeout,
		WriteTimeout:      ioTimeout,
	}
	slog.Info("serveur démarré", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("arrêt du serveur", "error", err)
		os.Exit(1)
	}
}

// loadConfig lit CONFIG_PATH. Une configuration refusée arrête le démarrage plutôt
// que de fonctionner autrement qu'annoncé.
func loadConfig() config.Config {
	loaded, err := config.Load(os.Getenv("CONFIG_PATH"), os.Getenv)
	if err != nil {
		slog.Error("démarrage impossible", "error", err)
		os.Exit(1)
	}
	return loaded
}

// repository choisit le stockage : JOURNAL_PATH désigne un fichier conservé entre deux
// démarrages ; sans lui, le journal reste en mémoire et disparaît à l'arrêt.
func repository() entries.Repository {
	path := os.Getenv("JOURNAL_PATH")
	if path == "" {
		slog.Warn("journal en mémoire : tout sera perdu à l'arrêt")
		return entries.NewMemoryRepository()
	}
	repo, err := entries.OpenFileRepository(path)
	if err != nil {
		slog.Error("démarrage impossible", "error", err)
		os.Exit(1)
	}
	slog.Info("journal conservé dans un fichier")
	return repo
}

func routerConfig(loaded config.Config) httpapi.Config {
	journal := entries.NewJournal(repository(),
		entries.Sources{Now: time.Now, NewID: rand.Text})
	router := httpapi.Config{
		Engine:    newEngine(journal, loaded.Provider),
		Now:       time.Now,
		StaticDir: os.Getenv("STATIC_DIR"),
	}
	if p := loaded.STT; p != nil {
		router.Transcriber = speech.NewOpenAICompatible(speech.Settings{
			BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey,
		})
		slog.Info("transcription activée", "provider", p.Name, "model", p.Model)
	}
	return router
}

// newEngine branche le modèle de compréhension s'il est configuré.
func newEngine(journal *entries.Journal, p *config.Provider) *conversation.Engine {
	engine := conversation.NewEngine(journal, time.Now)
	if p != nil {
		engine.UseInterpreter(understanding.NewOpenAICompatible(understanding.Settings{
			BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey, ReasoningEffort: p.ReasoningEffort,
		}))
		slog.Info("compréhension par modèle", "provider", p.Name, "model", p.Model)
	}
	return engine
}
