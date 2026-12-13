package auth

import "movie-reservation-system/internal/users"

type Service struct {
	users *users.Repository
}

func NewService(u *users.Repository) *Service {
	return &Service{users: u}
}
