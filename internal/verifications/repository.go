package verifications

import (
	"context"

	"gorm.io/gorm"
)

func (r *Repository) WithTx(tx *gorm.DB) *Repository {
	return &Repository{db: tx}
}

func (r *Repository) Create(ctx context.Context, verification *Verification) error {
	return r.db.WithContext(ctx).Create(verification).Error
}
