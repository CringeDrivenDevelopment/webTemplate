package report

import (
	"backend/internal/clients"
	"backend/internal/infra"
)

type Service struct {
	logger       *infra.Logger
	wbClient     clients.WBClient
	ozonClient   clients.OzonClient
	yandexClient clients.YandexClient
}

func NewService(logger *infra.Logger, wbClient clients.WBClient, ozonClient clients.OzonClient) *Service {
	return &Service{logger: logger, wbClient: wbClient, ozonClient: ozonClient}
}
