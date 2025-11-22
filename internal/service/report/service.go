package report

import (
	"backend/internal/infra"
	"backend/internal/service"
)

type Service struct {
	logger      *infra.Logger
	wbService   service.WBSecvice
	ozonService service.OzonService
}

func NewService(logger *infra.Logger, wbService service.WBSecvice, ozonService service.OzonService) *Service {
	return &Service{logger: logger, wbService: wbService, ozonService: ozonService}
}
