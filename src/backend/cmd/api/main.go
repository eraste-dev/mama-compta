// Commande api : démarre le serveur HTTP de Maman Compta.
package main

import (
	"cmp"
	"log/slog"
	"net/http"
	"os"
	"time"

	"mamancompta/internal/config"
	"mamancompta/internal/httpapi"
)

// Délais bornés pour qu'un client lent ne bloque pas le serveur.
const (
	headerTimeout = 5 * time.Second
	readTimeout   = 30 * time.Second
	// writeTimeout couvre une réponse qui enchaîne deux modèles (le premier échoue après son délai, le suivant répond) :
	// il doit rester au-dessus de la somme de leurs délais.
	writeTimeout = 90 * time.Second
)

// main assemble les dépendances (point d'assemblage unique) et écoute sur HTTP_ADDR,
// par défaut la seule boucle locale. STATIC_DIR désigne l'interface compilée.
func main() {
	server := &http.Server{
		Addr:              cmp.Or(os.Getenv("HTTP_ADDR"), "127.0.0.1:8080"),
		Handler:           httpapi.NewRouter(routerConfig(loadConfig())),
		ReadHeaderTimeout: headerTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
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
