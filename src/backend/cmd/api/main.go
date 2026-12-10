// Commande api : démarre le serveur HTTP de Maman Compta.
package main

import (
	"cmp"
	"crypto/rand"
	"log/slog"
	"net/http"
	"os"
	"time"

	"mamancompta/internal/conversation"
	"mamancompta/internal/entries"
	"mamancompta/internal/httpapi"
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
			Engine:    conversation.NewEngine(journal, time.Now),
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
