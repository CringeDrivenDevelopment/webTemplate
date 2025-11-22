package report

import "backend/internal/infra"

type Service struct {
	logger *infra.Logger
}

func NewService(logger *infra.Logger) *Service {
	return &Service{logger: logger}
}
