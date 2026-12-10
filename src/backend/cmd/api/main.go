// Commande api : démarre le serveur HTTP de Maman Compta.
package main

import (
	"cmp"
	"log/slog"
	"net/http"
	"os"
	"time"

	"mamancompta/internal/httpapi"
)

// Délais bornés pour qu'un client lent ne bloque pas le serveur.
const (
	headerTimeout = 5 * time.Second
	ioTimeout     = 30 * time.Second
)

// main écoute sur HTTP_ADDR, par défaut la seule boucle locale.
func main() {
	server := &http.Server{
		Addr:              cmp.Or(os.Getenv("HTTP_ADDR"), "127.0.0.1:8080"),
		Handler:           httpapi.NewRouter(),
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
