package verifications

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *Repository) WithTx(tx *gorm.DB) *Repository {
	return &Repository{db: tx}
}

func (r *Repository) FindByHashedToken(ctx context.Context, hashedToken string) (*Verification, error) {
	var verification Verification

	if err := r.db.WithContext(ctx).Where("hashed_token = ?", hashedToken).First(&verification).Error; err != nil {
		return nil, err
	}

	return &verification, nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Verification{}, "id = ?", id).Error
}

func (r *Repository) Create(ctx context.Context, verification *Verification) error {
	return r.db.WithContext(ctx).Create(verification).Error
}

func (r *Repository) FindByToken(ctx context.Context, token string) (*Verification, error) {
	var verification Verification
	if err := r.db.WithContext(ctx).Where("hashed_token=?", token).Find(&verification).Error; err != nil {
		return nil, err
	}

	return &verification, nil
}
