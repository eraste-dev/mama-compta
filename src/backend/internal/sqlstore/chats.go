package sqlstore

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"mamancompta/internal/chat"
)

// Chats conserve les conversations (FR-039).
//
// Pattern : Repository, Adapter du port chat.Repository.
type Chats struct{ db *gorm.DB }

var _ chat.Repository = (*Chats)(nil)

// Chats retourne le stockage des conversations de cette base.
func (s *Store) Chats() *Chats { return &Chats{db: s.db} }

// AddUserLine voir chat.Repository. Tout se passe dans une transaction : pas de ligne sans conversation.
func (r *Chats) AddUserLine(ctx context.Context, merchantID, chatID, title string, line chat.Line) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		tx.Model(&chatRow{}).Where("merchant_id = ? AND id = ?", merchantID, chatID).Count(&count)
		if count == 0 {
			if err := makeRoom(tx, merchantID); err != nil {
				return err
			}
			if err := ensureMerchant(tx, merchantID, line.At); err != nil {
				return err
			}
			row := chatRow{MerchantID: merchantID, ID: chatID, Title: title, ChangedAt: nanos(line.At)}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
				return err
			}
		}
		return appendLine(tx, merchantID, chatID, line)
	})
}

// makeRoom supprime la plus ancienne conversation non épinglée quand la limite est atteinte.
func makeRoom(tx *gorm.DB, merchantID string) error {
	var count int64
	tx.Model(&chatRow{}).Where("merchant_id = ?", merchantID).Count(&count)
	if count < chat.MaxPerMerch {
		return nil
	}
	var oldest chatRow
	err := tx.Where("merchant_id = ? AND pinned = 0", merchantID).Order("updated_at").First(&oldest).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return tx.Delete(&oldest).Error
}

func appendLine(tx *gorm.DB, merchantID, chatID string, line chat.Line) error {
	var lines int64
	tx.Model(&chatLineRow{}).Where("merchant_id = ? AND chat_id = ?", merchantID, chatID).Count(&lines)
	if lines >= chat.MaxLines {
		return chat.ErrFull
	}
	row := chatLineRow{MerchantID: merchantID, ChatID: chatID, Author: line.Author, Text: line.Text, At: nanos(line.At)}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	return tx.Model(&chatRow{}).Where("merchant_id = ? AND id = ?", merchantID, chatID).
		Update("updated_at", nanos(line.At)).Error
}

// AddReply voir chat.Repository.
func (r *Chats) AddReply(ctx context.Context, merchantID, chatID string, line chat.Line) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		tx.Model(&chatRow{}).Where("merchant_id = ? AND id = ?", merchantID, chatID).Count(&count)
		if count == 0 {
			return chat.ErrNotFound
		}
		return appendLine(tx, merchantID, chatID, line)
	})
}

// List voir chat.Repository.
func (r *Chats) List(ctx context.Context, merchantID string, since time.Time) ([]chat.Chat, error) {
	var rows []chatRow
	err := r.db.WithContext(ctx).Where("merchant_id = ? AND updated_at >= ?", merchantID, nanos(since)).
		Order("pinned DESC, updated_at DESC").Find(&rows).Error
	chats := make([]chat.Chat, 0, len(rows))
	for _, row := range rows {
		chats = append(chats, chat.Chat{ID: row.ID, Title: row.Title, Pinned: row.Pinned, UpdatedAt: instant(row.ChangedAt)})
	}
	return chats, err
}

// Lines voir chat.Repository.
func (r *Chats) Lines(ctx context.Context, merchantID, chatID string, since time.Time) ([]chat.Line, error) {
	var count int64
	r.db.WithContext(ctx).Model(&chatRow{}).
		Where("merchant_id = ? AND id = ? AND updated_at >= ?", merchantID, chatID, nanos(since)).Count(&count)
	if count == 0 {
		return nil, chat.ErrNotFound
	}
	var rows []chatLineRow
	err := r.db.WithContext(ctx).Where("merchant_id = ? AND chat_id = ?", merchantID, chatID).Order("seq").Find(&rows).Error
	lines := make([]chat.Line, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, chat.Line{Author: row.Author, Text: row.Text, At: instant(row.At)})
	}
	return lines, err
}

// Recent voir chat.Repository : les dernières lignes d'abord en base, remises dans l'ordre ensuite.
func (r *Chats) Recent(ctx context.Context, merchantID, chatID string, since time.Time, limit int) ([]chat.Line, error) {
	var count int64
	r.db.WithContext(ctx).Model(&chatRow{}).
		Where("merchant_id = ? AND id = ? AND updated_at >= ?", merchantID, chatID, nanos(since)).Count(&count)
	if count == 0 {
		return nil, chat.ErrNotFound
	}
	var rows []chatLineRow
	err := r.db.WithContext(ctx).Where("merchant_id = ? AND chat_id = ?", merchantID, chatID).
		Order("seq DESC").Limit(limit).Find(&rows).Error
	lines := make([]chat.Line, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		lines = append(lines, chat.Line{Author: rows[i].Author, Text: rows[i].Text, At: instant(rows[i].At)})
	}
	return lines, err
}

func (r *Chats) update(ctx context.Context, merchantID, chatID string, column string, value any) error {
	result := r.db.WithContext(ctx).Model(&chatRow{}).
		Where("merchant_id = ? AND id = ?", merchantID, chatID).Update(column, value)
	if result.Error == nil && result.RowsAffected == 0 {
		return chat.ErrNotFound
	}
	return result.Error
}

// Rename voir chat.Repository.
func (r *Chats) Rename(ctx context.Context, merchantID, chatID, title string) error {
	return r.update(ctx, merchantID, chatID, "title", title)
}

// Pin voir chat.Repository.
func (r *Chats) Pin(ctx context.Context, merchantID, chatID string, pinned bool) error {
	return r.update(ctx, merchantID, chatID, "pinned", pinned)
}

// Delete voir chat.Repository ; les échanges partent avec la conversation (ON DELETE CASCADE).
func (r *Chats) Delete(ctx context.Context, merchantID, chatID string) error {
	result := r.db.WithContext(ctx).Where("merchant_id = ? AND id = ?", merchantID, chatID).Delete(&chatRow{})
	if result.Error == nil && result.RowsAffected == 0 {
		return chat.ErrNotFound
	}
	return result.Error
}

// Purge voir chat.Repository.
func (r *Chats) Purge(ctx context.Context, before time.Time) error {
	return r.db.WithContext(ctx).Where("updated_at < ?", nanos(before)).Delete(&chatRow{}).Error
}
