package main

import (
	"log/slog"
	"time"

	"mamancompta/internal/activity"
	"mamancompta/internal/admin"
)

// auditOfClear écrit « logs vidés, par qui » dans le journal d'audit du back-office (FR-031).
type auditOfClear struct{ audit *admin.Audit }

func (a auditOfClear) RecordClear(actor string) error {
	return a.audit.Record(admin.Event{At: time.Now().UTC(), Actor: actor, Action: "logs_clear", Result: "ok"})
}

// clearAudit rend l'auditeur du back-office ; nil sans back-office (personne ne peut alors vider).
func clearAudit(office *admin.Backoffice) activity.Auditor {
	if office == nil {
		return nil
	}
	return auditOfClear{office.Audit()}
}

// activityTrail assemble le journal d'logs (FR-044) : l'observateur qui écrit les traces hors du chemin
// de la conversation, et le service qui les lit pour le back-office. Sans base, les traces restent en mémoire.
func activityTrail(repo activity.Repository, office *admin.Backoffice) (activity.Observer, *activity.Service) {
	if repo == nil {
		repo = activity.NewMemory()
		slog.Warn("logs en mémoire : perdue à l'arrêt")
	}
	recorder := activity.NewRecorder(repo, time.Now)
	return activity.Observer{Sink: recorder, Now: time.Now}, activity.NewService(repo, time.Now, clearAudit(office))
}
