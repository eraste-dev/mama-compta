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
	journal := entries.NewJournal(entries.NewMemoryRepository(),
		entries.Sources{Now: time.Now, NewID: rand.Text})
	server := &http.Server{
		Addr: cmp.Or(os.Getenv("HTTP_ADDR"), "127.0.0.1:8080"),
		Handler: httpapi.NewRouter(httpapi.Config{
			Engine:    newEngine(journal),
			Now:       time.Now,
			StaticDir: os.Getenv("STATIC_DIR"),
		}),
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

// newEngine branche le fournisseur décrit par CONFIG_PATH. Une configuration
// refusée arrête le démarrage plutôt que de fonctionner autrement qu'annoncé.
func newEngine(journal *entries.Journal) *conversation.Engine {
	loaded, err := config.Load(os.Getenv("CONFIG_PATH"), os.Getenv)
	if err != nil {
		slog.Error("démarrage impossible", "error", err)
		os.Exit(1)
	}
	engine := conversation.NewEngine(journal, time.Now)
	if p := loaded.Provider; p != nil {
		engine.UseInterpreter(understanding.NewOpenAICompatible(understanding.Settings{
			BaseURL: p.BaseURL, Model: p.Model, APIKey: p.APIKey, ReasoningEffort: p.ReasoningEffort,
		}))
		slog.Info("compréhension par modèle", "provider", p.Name, "model", p.Model)
	}
	return engine
}
