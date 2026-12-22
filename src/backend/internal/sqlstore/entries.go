package sqlstore

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"mamancompta/internal/entries"
)

// Entries est l'adaptateur SQL du port entries.Repository (pattern Repository, Adapter).
type Entries struct{ db *gorm.DB }

var _ entries.Repository = (*Entries)(nil)

// Entries retourne le journal de cette base.
func (s *Store) Entries() *Entries { return &Entries{db: s.db} }

// Append implémente entries.Repository : la commerçante est créée au besoin, dans la même
// transaction que l'écriture.
func (r *Entries) Append(ctx context.Context, entry entries.Entry) error {
	row := rowOfEntry(entry)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureMerchant(tx, entry.MerchantID, entry.RecordedAt); err != nil {
			return err
		}
		return tx.Create(&row).Error
	})
}

// List implémente entries.Repository, dans l'ordre d'ajout.
func (r *Entries) List(ctx context.Context, merchantID string) ([]entries.Entry, error) {
	var rows []entryRow
	err := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID).Order("seq").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	list := make([]entries.Entry, len(rows))
	for i, row := range rows {
		list[i] = row.entry()
	}
	return list, nil
}

// AppendSettlement implémente entries.Repository. Le règlement doit viser une écriture existante
// (clé étrangère) : sinon la base le refuse.
func (r *Entries) AppendSettlement(ctx context.Context, settlement entries.Settlement) error {
	row := rowOfSettlement(settlement)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureMerchant(tx, settlement.MerchantID, settlement.RecordedAt); err != nil {
			return err
		}
		return tx.Create(&row).Error
	})
}

// ListSettlements implémente entries.Repository, dans l'ordre d'ajout.
func (r *Entries) ListSettlements(ctx context.Context, merchantID string) ([]entries.Settlement, error) {
	var rows []settlementRow
	err := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID).Order("seq").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	list := make([]entries.Settlement, len(rows))
	for i, row := range rows {
		list[i] = row.settlement()
	}
	return list, nil
}

// Erase implémente entries.Repository (FR-019). C'est la seule suppression permise : elle lève
// le garde-fou le temps d'une transaction, puis le remet. Les règlements partent avant les
// écritures qu'ils visent.
func (r *Entries) Erase(ctx context.Context, merchantID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&eraseGuard{MerchantID: merchantID}).Error; err != nil {
			return err
		}
		return errors.Join(
			tx.Where("merchant_id = ?", merchantID).Delete(&settlementRow{}).Error,
			tx.Where("merchant_id = ?", merchantID).Delete(&entryRow{}).Error,
			tx.Where("merchant_id = ?", merchantID).Delete(&accountRow{}).Error, // le numéro part avec le reste (FR-019)
			tx.Where("merchant_id = ?", merchantID).Delete(&chatRow{}).Error,    // conversations et échanges (FR-039)
			tx.Where("merchant_id = ?", merchantID).Delete(&eraseGuard{}).Error,
		)
	})
}

// ensureMerchant crée la commerçante si elle n'existe pas ; sans effet sinon.
func ensureMerchant(tx *gorm.DB, id string, at time.Time) error {
	return tx.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&merchantRow{ID: id, CreatedAt: nanos(at)}).Error
}
