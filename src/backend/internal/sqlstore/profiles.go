package sqlstore

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"mamancompta/internal/profile"
)

// Profiles conserve les choix des commerçantes (FR-032).
//
// Pattern : Repository, Adapter du port profile.Repository.
type Profiles struct{ db *gorm.DB }

var _ profile.Repository = (*Profiles)(nil)

// Profiles retourne le stockage des profils de cette base.
func (s *Store) Profiles() *Profiles { return &Profiles{db: s.db} }

func profileOf(row profileRow) profile.Profile {
	return profile.Profile{MerchantID: row.MerchantID, DigestEnabled: row.DigestEnabled, DigestHour: row.DigestHour}
}

// Enroll crée le profil par défaut, ou retourne l'existant sans le modifier.
// Erreur : profile.ErrInvalid si l'identifiant est vide.
func (r *Profiles) Enroll(ctx context.Context, merchantID string) (profile.Profile, error) {
	if merchantID == "" {
		return profile.Profile{}, profile.ErrInvalid
	}
	var created profile.Profile
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureMerchant(tx, merchantID, now()); err != nil {
			return err
		}
		row := profileRow{MerchantID: merchantID, DigestEnabled: true, DigestHour: profile.DefaultDigestHour}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
			return err
		}
		var stored profileRow
		if err := tx.Where("merchant_id = ?", merchantID).First(&stored).Error; err != nil {
			return err
		}
		created = profileOf(stored)
		return nil
	})
	return created, err
}

// Get retourne le profil, s'il existe.
func (r *Profiles) Get(ctx context.Context, merchantID string) (profile.Profile, bool, error) {
	var row profileRow
	err := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return profile.Profile{}, false, nil
	}
	if err != nil {
		return profile.Profile{}, false, err
	}
	return profileOf(row), true, nil
}

// Save enregistre le profil. Erreur : profile.ErrInvalid (identifiant vide, heure hors de 0 à 23).
func (r *Profiles) Save(ctx context.Context, p profile.Profile) error {
	if p.MerchantID == "" || p.DigestHour < 0 || p.DigestHour > 23 {
		return profile.ErrInvalid
	}
	row := profileRow{MerchantID: p.MerchantID, DigestEnabled: p.DigestEnabled, DigestHour: p.DigestHour}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureMerchant(tx, p.MerchantID, now()); err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error
	})
}

// List retourne tous les profils, classés par identifiant pour un ordre stable.
func (r *Profiles) List(ctx context.Context) ([]profile.Profile, error) {
	var rows []profileRow
	if err := r.db.WithContext(ctx).Order("merchant_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	all := make([]profile.Profile, len(rows))
	for i, row := range rows {
		all[i] = profileOf(row)
	}
	return all, nil
}

// Erase retire le profil et les marqueurs d'envoi de la commerçante (FR-019).
func (r *Profiles) Erase(ctx context.Context, merchantID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return errors.Join(
			tx.Where("merchant_id = ?", merchantID).Delete(&digestRow{}).Error,
			tx.Where("merchant_id = ?", merchantID).Delete(&profileRow{}).Error,
		)
	})
}
