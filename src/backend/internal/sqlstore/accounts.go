package sqlstore

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"mamancompta/internal/account"
)

// attemptsKept est la durée de conservation des essais : au-delà, ils ne servent plus à rien.
const attemptsKept = 24 * time.Hour

// Accounts conserve les comptes facultatifs (FR-037).
//
// Pattern : Repository, Adapter du port account.Repository.
type Accounts struct{ db *gorm.DB }

var _ account.Repository = (*Accounts)(nil)

// Accounts retourne le stockage des comptes de cette base.
func (s *Store) Accounts() *Accounts { return &Accounts{db: s.db} }

// Create enregistre un compte pour une commerçante qui existe (clé étrangère).
func (r *Accounts) Create(ctx context.Context, record account.Record) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if exists(tx, "merchant_id = ?", record.MerchantID) {
			return account.ErrHasAccount
		}
		if exists(tx, "phone_hash = ?", record.PhoneHash) {
			return account.ErrTaken
		}
		return tx.Create(&accountRow{
			MerchantID: record.MerchantID, PhoneCipher: record.PhoneCipher, PhoneHash: record.PhoneHash,
			PasswordHash: record.PasswordHash, Blocked: record.Blocked, CreatedAt: nanos(record.CreatedAt),
		}).Error
	})
}

func exists(tx *gorm.DB, query string, arg string) bool {
	var count int64
	tx.Model(&accountRow{}).Where(query, arg).Count(&count)
	return count > 0
}

// ByPhone retrouve un compte par l'empreinte de son numéro.
func (r *Accounts) ByPhone(ctx context.Context, phoneHash string) (account.Record, error) {
	var row accountRow
	err := r.db.WithContext(ctx).Where("phone_hash = ?", phoneHash).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return account.Record{}, account.ErrNotFound
	}
	return toRecord(row), err
}

// List retourne tous les comptes, du plus ancien au plus récent.
func (r *Accounts) List(ctx context.Context) ([]account.Record, error) {
	var rows []accountRow
	if err := r.db.WithContext(ctx).Order("created_at, merchant_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	records := make([]account.Record, 0, len(rows))
	for _, row := range rows {
		records = append(records, toRecord(row))
	}
	return records, nil
}

// SetBlocked bloque ou débloque un compte.
func (r *Accounts) SetBlocked(ctx context.Context, merchantID string, blocked bool) error {
	result := r.db.WithContext(ctx).Model(&accountRow{}).Where("merchant_id = ?", merchantID).Update("blocked", blocked)
	if result.Error == nil && result.RowsAffected == 0 {
		return account.ErrNotFound
	}
	return result.Error
}

// AddAttempt note un essai et purge les plus vieux.
func (r *Accounts) AddAttempt(ctx context.Context, key string, at time.Time) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		purge := tx.Where("at < ?", nanos(at.Add(-attemptsKept))).Delete(&attemptRow{}).Error
		return errors.Join(purge, tx.Create(&attemptRow{Key: key, At: nanos(at)}).Error)
	})
}

// CountAttempts compte les essais d'une clé depuis la date donnée.
func (r *Accounts) CountAttempts(ctx context.Context, key string, since time.Time) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&attemptRow{}).Where("key = ? AND at >= ?", key, nanos(since)).Count(&count).Error
	return int(count), err
}

func toRecord(row accountRow) account.Record {
	return account.Record{
		MerchantID: row.MerchantID, PhoneCipher: row.PhoneCipher, PhoneHash: row.PhoneHash,
		PasswordHash: row.PasswordHash, Blocked: row.Blocked, CreatedAt: instant(row.CreatedAt),
	}
}
