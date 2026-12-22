package sqlstore

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"mamancompta/internal/conversation"
)

// Consents conserve l'accord des commerçantes (FR-018) : il survit au redémarrage.
//
// Pattern : Repository, Adapter du port conversation.Consents. Ajout seul, comme le journal.
type Consents struct{ db *gorm.DB }

var _ conversation.Consents = (*Consents)(nil)

// Consents retourne le stockage des accords de cette base.
func (s *Store) Consents() *Consents { return &Consents{db: s.db} }

// Find retourne le dernier accord, s'il existe.
func (r *Consents) Find(ctx context.Context, merchantID string) (conversation.Consent, bool, error) {
	var row consentRow
	err := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID).Order("seq DESC").Limit(1).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return conversation.Consent{}, false, nil
	}
	if err != nil {
		return conversation.Consent{}, false, err
	}
	return conversation.Consent{At: instant(row.GivenAt), TextVersion: row.TextVersion, MessageID: row.MessageID}, true, nil
}

// Save ajoute un accord ; la commerçante est créée au besoin.
func (r *Consents) Save(ctx context.Context, merchantID string, consent conversation.Consent) error {
	row := consentRow{
		MerchantID: merchantID, GivenAt: nanos(consent.At), TextVersion: consent.TextVersion,
		MessageID: consent.MessageID,
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureMerchant(tx, merchantID, consent.At); err != nil {
			return err
		}
		return tx.Create(&row).Error
	})
}

// Erase retire les accords d'une commerçante (FR-019), par la même porte que le journal.
func (r *Consents) Erase(ctx context.Context, merchantID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&eraseGuard{MerchantID: merchantID}).Error; err != nil {
			return err
		}
		return errors.Join(
			tx.Where("merchant_id = ?", merchantID).Delete(&consentRow{}).Error,
			tx.Where("merchant_id = ?", merchantID).Delete(&eraseGuard{}).Error,
		)
	})
}
