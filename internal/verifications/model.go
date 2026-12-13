package verifications

import (
	"movie-reservation-system/internal/users"
	"time"

	"github.com/google/uuid"
)

type Verification struct {
	ID          uuid.UUID `gorm:"type:uuid;not null;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	HashedToken string    `gorm:"uniqueIndex;not null" json:"-"`
	ExpiresAt   time.Time `gorm:"not null" json:"expires_at"`

	User users.User `gorm:"constraint:OnDelete:CASCADE" json:"-"`
}
