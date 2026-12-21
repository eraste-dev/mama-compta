package sqlstore

import (
	"context"
	"time"

	"gorm.io/gorm"

	"mamancompta/internal/activity"
)

// activityRow est une trace d'appel à un modèle (FR-044) : des métadonnées seulement.
type activityRow struct {
	Seq        int64 `gorm:"primaryKey;autoIncrement"`
	At         int64
	Action     string
	Provider   string
	Model      string
	Rank       int
	DurationMs int64
	Result     string
	Intent     string
}

func (activityRow) TableName() string { return "ai_activity" }

// Activity est l'adaptateur SQL du port activity.Repository (pattern Repository, Adapter).
type Activity struct{ db *gorm.DB }

var _ activity.Repository = (*Activity)(nil)

// Activity retourne le journal d'activité de cette base.
func (s *Store) Activity() *Activity { return &Activity{db: s.db} }

// Append implémente activity.Repository : un lot, une transaction, un seul aller-retour d'écriture.
func (r *Activity) Append(ctx context.Context, events []activity.Event) error {
	if len(events) == 0 {
		return nil
	}
	rows := make([]activityRow, len(events))
	for i, e := range events {
		rows[i] = activityRow{
			At: nanos(e.At), Action: string(e.Action), Provider: e.Provider, Model: e.Model, Rank: e.Rank,
			DurationMs: e.DurationMs, Result: string(e.Result), Intent: e.Intent,
		}
	}
	return r.db.WithContext(ctx).Create(&rows).Error
}

// List implémente activity.Repository.
func (r *Activity) List(ctx context.Context, filter activity.Filter) ([]activity.Event, error) {
	query := r.db.WithContext(ctx).Order("at DESC, seq DESC")
	if filter.Action != "" {
		query = query.Where("action = ?", string(filter.Action))
	}
	if filter.Provider != "" {
		query = query.Where("provider = ?", filter.Provider)
	}
	if filter.Result != "" {
		query = query.Where("result = ?", string(filter.Result))
	}
	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	return eventsOf(query)
}

// Purge implémente activity.Repository.
func (r *Activity) Purge(ctx context.Context, before time.Time) error {
	return r.db.WithContext(ctx).Where("at < ?", nanos(before)).Delete(&activityRow{}).Error
}

// Clear implémente activity.Repository.
func (r *Activity) Clear(ctx context.Context) error {
	return r.db.WithContext(ctx).Where("1 = 1").Delete(&activityRow{}).Error
}

func eventsOf(query *gorm.DB) ([]activity.Event, error) {
	var rows []activityRow
	if err := query.Find(&rows).Error; err != nil {
		return nil, err
	}
	events := make([]activity.Event, len(rows))
	for i, row := range rows {
		events[i] = activity.Event{
			At: instant(row.At), Action: activity.Action(row.Action), Provider: row.Provider, Model: row.Model,
			Rank: row.Rank, DurationMs: row.DurationMs, Result: activity.Result(row.Result), Intent: row.Intent,
		}
	}
	return events, nil
}
