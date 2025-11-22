package service

import (
	"context"

	"backend/internal/infra/queries"
	"backend/internal/models"
)

type WBSecvice interface {
	GetWBTurnover(ctx context.Context, space models.Report) (int, error)
	GetWBPointInfo(ctx context.Context, args models.PointInfoData) (models.PointInfoResult, error)
	GetWBCheckPoint(ctx context.Context, space models.Report) (bool, error)
	GetWBReport(ctx context.Context, space models.Report) (models.WBResult, error)
}
type OzonService interface {
	GetOzonReport(ctx context.Context, space models.Report) (models.OzonReuslt, error)
}
type ReportService interface {
	GetOptimalRent(ctx context.Context, space models.Report) (int, error)
	GetReport(ctx context.Context, space models.Report) (models.ReportResult, error)
}

// AuthService defines auth service interface

type AuthService interface {
	VerifyToken(authHeader string) (string, error)

	VerifyPassword(user queries.User, password string) error

	GenerateToken(userID string) (string, error)
}

// UserService defines user service interface

type UserService interface {
	Create(ctx context.Context, email, password string) (string, error)

	GetByID(ctx context.Context, id string) (queries.User, error)

	GetByEmail(ctx context.Context, email string) (queries.User, error)
}
