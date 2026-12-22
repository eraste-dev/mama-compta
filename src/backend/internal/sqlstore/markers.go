package sqlstore

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"mamancompta/internal/digest"
)

// Markers garde « un bilan par commerçante et par jour » : le jour est réservé avant l'envoi,
// donc jamais deux envois, même après un redémarrage (D5).
//
// Pattern : Repository, Adapter du port digest.Markers.
type Markers struct{ db *gorm.DB }

var _ digest.Markers = (*Markers)(nil)

// Markers retourne les marqueurs d'envoi de cette base.
func (s *Store) Markers() *Markers { return &Markers{db: s.db} }

// Begin réserve le jour. ok est faux si le bilan est parti, en cours, trop récemment échoué ou
// abandonné ; attempt est le numéro de cet essai, à partir de 1.
func (r *Markers) Begin(ctx context.Context, merchantID string, day, at time.Time) (attempt int, ok bool, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row digestRow
		found := tx.Where("merchant_id = ? AND day = ?", merchantID, nanos(day)).First(&row)
		if found.Error != nil && !errors.Is(found.Error, gorm.ErrRecordNotFound) {
			return found.Error
		}
		seen := found.Error == nil
		if seen && (digest.Status(row.Status) != digest.Failed || row.Attempts >= digest.MaxAttempts ||
			at.Sub(instant(row.ChangedAt)) < digest.RetryDelay) {
			return nil
		}
		next := digestRow{
			MerchantID: merchantID, Day: nanos(day), Status: string(digest.Sending),
			Attempts: row.Attempts + 1, ChangedAt: nanos(at),
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&next).Error; err != nil {
			return err
		}
		attempt, ok = next.Attempts, true
		return nil
	})
	return attempt, ok, err
}

// Finish note le résultat de l'envoi.
func (r *Markers) Finish(ctx context.Context, merchantID string, day time.Time, status digest.Status) error {
	return r.db.WithContext(ctx).Model(&digestRow{}).
		Where("merchant_id = ? AND day = ?", merchantID, nanos(day)).
		Update("status", string(status)).Error
}
