package verifications

import (
	"context"
)

func (r *Repository) Create(ctx context.Context, verification *Verification) error {
	return r.db.WithContext(ctx).Create(verification).Error
}
