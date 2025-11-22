package yandex

import (
	"context"
	"net/http"

	"github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/dto"
)

type Service struct {
	httpClient *http.Client
}

func NewService() *Service {
	return &Service{
		httpClient: &http.Client{},
	}
}

func (s *Service) Map(ctx context.Context, data dto.YandexMapRequest) (dto.YandexMapResponse, error) {
	bodyString, err := s.marshal(data)
	if err != nil {
		return dto.YandexMapResponse{}, err
	}

	var resp dto.YandexMapResponse

	if err := s.execute(
		ctx,
		bodyString,
		"https://logistics.market.yandex.ru/api/resolve/?r=tpl/partner/getTplPartnerRecommendedBuildings:getTplPartnerRecommendedBuildings",
		http.MethodPost,
		resp,
	); err != nil {
		return dto.YandexMapResponse{}, err
	}

	return resp, nil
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
		resp,
	); err != nil {
		return dto.YandexMapBuildingResponse{}, err
	}

	return resp, nil
}
