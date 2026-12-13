package auth

import (
	"context"
	"errors"
	"movie-reservation-system/internal/users"
	"movie-reservation-system/internal/verifications"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	db            *gorm.DB
	users         *users.Repository
	verifications *verifications.Repository
	jwtSecret     string
	jwtExpiry     time.Duration
}

func NewService(db *gorm.DB, u *users.Repository, v *verifications.Repository, secret string, expiry time.Duration) *Service {
	return &Service{db: db, users: u, verifications: v, jwtSecret: secret, jwtExpiry: expiry}
}

var ErrEmailTaken = errors.New("email already in use")

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*users.User, string, error) {
	_, err := s.users.FindByEmail(ctx, req.Email)
	if err == nil {
		return nil, "", ErrEmailTaken
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user := &users.User{
		FullName:       req.FullName,
		Email:          req.Email,
		HashedPassword: string(passwordHash),
		Role:           users.UserRole,
	}

	rawToken, tokenHash, err := verifications.GenerateToken()
	if err != nil {
		return nil, "", err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.users.WithTx(tx).Create(ctx, user); err != nil {
			return err
		}

		verification := &verifications.Verification{
			UserID:      user.ID,
			HashedToken: tokenHash,
			ExpiresAt:   time.Now().Add(24 * time.Hour),
		}

		return s.verifications.WithTx(tx).Create(ctx, verification)
	})
	if err != nil {
		return nil, "", err
	}

	return user, rawToken, nil
}

var ErrInvalidToken = errors.New("invalid verification token")
var ErrTokenExpired = errors.New("verification token expired")

func (s *Service) Verify(ctx context.Context, rawToken string) error {
	verification, err := s.verifications.FindByHashedToken(ctx, verifications.HashToken(rawToken))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidToken
	}
	if err != nil {
		return err
	}

	if time.Now().After(verification.ExpiresAt) {
		return ErrTokenExpired
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.users.WithTx(tx).MarkEmailVerified(ctx, verification.UserID); err != nil {
			return err
		}

		return s.verifications.WithTx(tx).Delete(ctx, verification.ID)
	})
}

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrEmailNotVerified = errors.New("email is not verified")

func (s *Service) Login(ctx context.Context, req LoginRequest) (string, *users.User, error) {
	user, err := s.users.FindByEmail(ctx, req.Email)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil, ErrInvalidCredentials
	}

	if err != nil {
		return "", nil, err
	}

	if user.EmailVerifiedAt == nil {
		return "", nil, ErrEmailNotVerified
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(req.Password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	token, err := s.generateToken(user)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}
