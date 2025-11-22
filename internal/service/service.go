package service

import (
	"context"

	"backend/internal/infra/queries"
	"backend/internal/models"
	"backend/internal/transport/api/dto"
	"github.com/labstack/echo/v4"
)

type ReportService interface {
	GetOptimalRent(ctx context.Context, space models.Report) (int, error)
	GetReport(ctx context.Context, space models.Report) (models.ReportResult, error)
}

// AuthService defines auth service interface
type AuthService interface {
	VerifyToken(authHeader string) (string, error)
	VerifyPassword(user queries.User, password string) error
	GenerateToken(userID string) (string, error)
	Login(ctx context.Context, email, password string) (string, error)
	GetMiddleware() echo.MiddlewareFunc
}

// UserService defines user service interface
type UserService interface {
	Register(ctx context.Context, email, password string) (string, error)
	GetByID(ctx context.Context, id string) (queries.User, error)
	GetByEmail(ctx context.Context, email string) (queries.User, error)
}

type YandexService interface {
	Building(ctx context.Context, data dto.YandexMapBuildingRequest) (dto.YandexMapBuildingResponse, error)
}

type OzonService interface {
	Scrape(ctx context.Context, lat, lon float64) (dto.CreationAvailabilityResponse, error)
}
