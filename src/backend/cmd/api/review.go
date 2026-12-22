package main

import (
	"crypto/rand"
	"log/slog"
	"os"
	"time"

	"mamancompta/internal/review"
)

// reviewQueue ouvre la file de revue humaine (FR-016). REVIEW_PATH désigne un fichier
// conservé entre deux démarrages ; sans lui, la file reste en mémoire. Un fichier
// corrompu arrête le démarrage : repartir d'une file tronquée perdrait des vocaux.
func reviewQueue() *review.Queue {
	path := os.Getenv("REVIEW_PATH")
	if path == "" {
		slog.Warn("file de revue en mémoire : tout sera perdu à l'arrêt")
	}
	queue, err := review.Open(path, review.Sources{Now: time.Now, NewID: rand.Text})
	if err != nil {
		fatal("file de revue", err)
	}
	return queue
}
