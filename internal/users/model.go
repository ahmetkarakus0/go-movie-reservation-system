package users

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role int

const (
	UserRole Role = iota
	AdminRole
)

func (r Role) String() string {
	switch r {
	case UserRole:
		return "user"
	case AdminRole:
		return "admin"
	default:
		return "unknown"
	}
}

func (r Role) MarshalText() ([]byte, error) {
	return []byte(r.String()), nil
}

type User struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FullName        string     `gorm:"not null" json:"full_name"`
	Email           string     `gorm:"uniqueIndex;not null" json:"email"`
	EmailVerifiedAt *time.Time `json:"-"`
	HashedPassword  string     `gorm:"not null" json:"-"`
	Role            Role       `gorm:"not null" json:"role"`
	CreatedAt       time.Time  `gorm:"not null;default:now()" json:"-"`
	UpdatedAt       time.Time  `gorm:"not null;default:now()" json:"-"`
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}
