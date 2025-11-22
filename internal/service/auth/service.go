package auth

import (
	"time"

	"backend/internal/infra"
	"backend/internal/repository"
)

type Service struct {
	secret     string
	expires    time.Duration
	repository repository.UserRepository
}

// NewService - создать новый экземпляр сервиса авторизации
func NewService(cfg *infra.Config, userRepository repository.UserRepository) *Service {
	return &Service{
		secret:     cfg.JwtSecret,
		expires:    time.Hour * 24,
		repository: userRepository,
	}
}
