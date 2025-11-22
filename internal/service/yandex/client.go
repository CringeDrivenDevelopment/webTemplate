package yandex

import (
	"context"
	"net/http"
	"time"

	"github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/dto"
)

type Service struct {
	httpClient *http.Client
	sk         string
	cookie     string
}

func NewService() *Service {
	return &Service{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		sk:     "sa9a1bd17db4344578e0d64fd0e1b5a82",
		cookie: "skid=6306990961763803409",
	}
}

func (s *Service) Building(ctx context.Context, data dto.YandexMapBuildingRequest) (dto.YandexMapBuildingResponse, error) {
	bodyString, err := s.marshal(data)
	if err != nil {
		return dto.YandexMapBuildingResponse{}, err
	}

	var resp dto.YandexMapBuildingResponse

	if err := s.execute(
		ctx,
		bodyString,
		"https://logistics.market.yandex.ru/api/resolve/?r=tpl%2Fpartner%2FgetTplPartnerPointAvailability%3AgetTplPartnerPointAvailability",
		http.MethodPost,
		&resp, // <<--- pass pointer so unmarshal populates it
	); err != nil {
		return dto.YandexMapBuildingResponse{}, err
	}

	return resp, nil
}
