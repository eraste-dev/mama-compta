package sqlstore

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Registry délivre et reconnaît les identifiants de commerçantes. Un identifiant délivré est
// aléatoire (130 bits) : on ne peut ni le deviner ni lire les données d'une autre (ADR-006).
type Registry struct{ db *gorm.DB }

// Registry retourne le registre des commerçantes de cette base.
func (s *Store) Registry() *Registry { return &Registry{db: s.db} }

// now est l'horloge des enregistrements créés par le registre et les profils.
var now = func() time.Time { return time.Now().UTC() }

// Issue crée une commerçante et retourne son identifiant : 26 caractères en minuscules et
// chiffres, compatibles avec le motif accepté par l'API.
func (r *Registry) Issue(ctx context.Context) (string, error) {
	id := strings.ToLower(rand.Text())
	err := r.db.WithContext(ctx).Create(&merchantRow{ID: id, CreatedAt: nanos(now())}).Error
	return id, err
}

// Exists dit si l'identifiant a été délivré (ou créé par une première écriture).
func (r *Registry) Exists(ctx context.Context, id string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&merchantRow{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
