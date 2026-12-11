package messages

import (
	"strconv"

	"mamancompta/internal/reporting"
)

// Textes des commandes du bilan du soir (FR-032).
var (
	// AskStopDigest demande confirmation avant d'arrêter le bilan automatique.
	AskStopDigest = fr.text("digest.askStop")
	// DigestStopped confirme l'arrêt ; le bilan reste disponible à la demande.
	DigestStopped = fr.text("digest.stopped")
	// DigestResumed confirme la reprise du bilan automatique.
	DigestResumed = fr.text("digest.resumed")
	// DigestUnavailable : le profil n'est pas branché, la commande ne peut rien faire.
	DigestUnavailable = fr.text("digest.unavailable")
)

// AskDigestHour relit l'heure d'envoi demandée.
func AskDigestHour(hour int) string { return fr.text("digest.askHour", "hour", strconv.Itoa(hour)) }

// DigestHourSet confirme la nouvelle heure d'envoi.
func DigestHourSet(hour int) string { return fr.text("digest.hourSet", "hour", strconv.Itoa(hour)) }

// Digest formule le bilan du soir (FR-032). Prudent : jamais de jugement, « environ » dès qu'une
// estimation entre en jeu, aucun montant quand rien n'est noté (NFR-015). waiting rappelle qu'une
// opération n'est pas encore confirmée, donc pas comptée (FR-007).
func Digest(d reporting.EveningSummary, waiting bool) string {
	if !d.HasData {
		return fr.text("digest.none") + waitingText(waiting)
	}
	out := body(d) + owed(d.ToCollect, d.ToPay)
	if d.Personal > 0 {
		out += fr.text("digest.personal", "amount", d.Personal.String())
	}
	return out + waitingText(waiting)
}

func body(d reporting.EveningSummary) string {
	about := ""
	if d.Estimated {
		about = fr.text("digest.about")
	}
	switch {
	case d.Sales == 0 && d.Expenses == 0:
		return fr.text("digest.nothingCollected")
	case d.Net < 0:
		return fr.text("digest.loss", "amount", (-d.Net).String())
	}
	return fr.text("digest.body", "about", about, "sales", d.Sales.String(),
		"expenses", d.Expenses.String(), "net", d.Net.String())
}

func waitingText(waiting bool) string {
	if !waiting {
		return ""
	}
	return fr.text("digest.waiting")
}
