package auth

import (
	"context"
	"errors"
	"movie-reservation-system/internal/users"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	users *users.Repository
}

func NewService(u *users.Repository) *Service {
	return &Service{users: u}
}

var ErrEmailTaken = errors.New("email already in use")

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*users.User, error) {
	_, err := s.users.FindByEmail(ctx, req.Email)
	if err == nil {
		return nil, ErrEmailTaken
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &users.User{
		FullName:       req.FullName,
		Email:          req.Email,
		HashedPassword: string(hash),
		Role:           users.UserRole,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
