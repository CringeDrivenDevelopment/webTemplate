package report

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"backend/internal/models"
)

func (s *Service) GetWBTurnover(ctx context.Context, space models.Report) (int, error) {
	url := fmt.Sprintf("https://pvz-map-backend.wildberries.ru/api/v1/turnover-predict?point.longitude=%f&point.latitude=%f&area=%d", space.Longitute, space.Latitude, space.Area)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	client := &http.Client{
		Timeout: time.Second * 5,
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			s.logger.Errorf("failed to close response body: %v", err)
		}
	}()
	var data TurnoverData
	d, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	err = json.Unmarshal(d, &data)
	if err != nil {
		return 0, err
	}

	return data.TurnoverYearPrediction[0], nil
}

func (s *Service) GetWBPointInfo(ctx context.Context, args models.PointInfoData) (models.PointInfoResult, error) {
	url := fmt.Sprintf("https://pvz-map-backend.wildberries.ru/api/v2/zone/point-info?point.longitude=%f&point.latitude=%f&area=%d&turnover=%d&rent=%d&salary=0&other_expensive=0", args.Longitute, args.Latitude, args.Area, args.Turnover, args.Rent)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return models.PointInfoResult{}, err
	}
	client := &http.Client{
		Timeout: time.Second * 5,
	}
	resp, err := client.Do(req)
	if err != nil {
		return models.PointInfoResult{}, err
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			s.logger.Errorf("failed to close response body: %v", err)
		}
	}()

	// Ваша логика обработки ответа...
	var data PointInfo
	d, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.PointInfoResult{}, err
	}
	err = json.Unmarshal(d, &data)
	if err != nil {
		return models.PointInfoResult{}, err
	}
	res := models.PointInfoResult{
		MinArea:     data.AreaInfo.MinArea,
		Tariff:      data.TariffsInfo[0].BaseTariff,
		BonusTariff: data.TariffsInfo[0].BonusTariff,
		Profit:      data.TariffsInfo[0].Profit,
		Reward:      data.TariffsInfo[0].Reward,
	}
	if data.SubsidiesInfo != nil {
		res.SubsidySize = data.SubsidiesInfo[0].SubsidySize
	}
	return res, nil

}

func (s *Service) GetWBCheckPoint(ctx context.Context, space models.Report) (bool, error) {
	url := fmt.Sprintf("https://pvz-map-backend.wildberries.ru/api/v2/map/check-point?point.longitude=%f&point.latitude=%f&area=%d", space.Longitute, space.Latitude, space.Area)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	client := &http.Client{
		Timeout: time.Second * 5,
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			s.logger.Errorf("failed to close response body: %v", err)
		}
	}()
	var data CheckPoint
	d, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(d, &data)
	if err != nil {
		return false, err
	}

	return data.CanOpen, nil

}
func (s *Service) GetWBReport(ctx context.Context, space models.Report) (models.WBResult, error) {
	var err error
	turnover, err := s.GetWBTurnover(ctx, space)
	if err != nil {
		return models.WBResult{}, err
	}
	checkPoint, err := s.GetWBCheckPoint(ctx, space)
	if err != nil {
		return models.WBResult{}, err
	}
	if !checkPoint {
		return models.WBResult{CannotOpen: true}, nil
	}

	pointInfo, err := s.GetWBPointInfo(ctx, models.PointInfoData{
		Report:   space,
		Turnover: turnover,
		Rent:     space.OptimalRent,
	})
	if err != nil {
		return models.WBResult{}, err
	}
	if space.Area < pointInfo.MinArea {
		return models.WBResult{SmallArea: true}, nil
	}
	return models.WBResult{
		PointInfoResult: pointInfo,
		Turnover:        turnover,
	}, nil

}
func (s *Service) GetReport(ctx context.Context, space models.Report) (models.ReportResult, error) {
	optimalRent, err := s.GetOptimalRent(ctx, space)
	if err != nil {
		return models.ReportResult{}, err
	}
	pointInfoWB, errWB := s.GetWBReport(ctx, space)
	if errWB != nil {
		return models.ReportResult{}, err
	}

	/* pointInfoOzon, errOzon := s.GetOzonReport(space)
	if errOzon != nil {
		return models.ReportResult{}, err
	} */

	resp := models.ReportResult{
		Recomendations: make([]string, 0),
	}
	if pointInfoWB.SubsidySize > 0 {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("WB дает субсидию в размере %d тысяч рублей в этом районе — повышенная привлекательность", pointInfoWB.SubsidySize))
	}
	/* if pointInfoOzon.SubsidySize > 0 {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Ozon дает субсидию в размере %d тысяч рублей в этом районе — повышенная привлекательность", pointInfoOzon.SubsidySize))
	} */
	if space.Rent/optimalRent*100 > 105 {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Стоимость выше рынка на %d — можно торговаться", space.Rent/optimalRent*100-100))
	}
	/* if pointInfoWB.CannotOpen && !pointInfoOzon.CannotOpen {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Можно открыть Ozon, но нельзя WB"))
	}
	if !pointInfoWB.CannotOpen && pointInfoOzon.CannotOpen {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Можно открыть WB, но нельзя Ozon"))
	}
	if pointInfoWB.SmallArea && !pointInfoOzon.SmallArea && !pointInfoOzon.CannotOpen{
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Площадь %d м² — подходит для Ozon, но  мала для WB",space.Area))
	}
	if pointInfoOzon.SmallArea && !pointInfoWB.SmallArea && !pointInfoWB.CannotOpen {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Площадь %d м² — подходит для WB, но  мала для Ozon",space.Area))
	} */
	resp.WBResult = models.WB{
		Profit:    pointInfoWB.Profit,
		Reward:    pointInfoWB.Reward,
		CanOpen:   !pointInfoWB.CannotOpen,
		SmallArea: pointInfoWB.SmallArea,
		Turnover:  pointInfoWB.Turnover,
		Score:     0,
	}
	resp.OptimalRent = optimalRent
	return resp, nil
}
func (s *Service) GetOptimalRent(ctx context.Context, space models.Report) (int, error) {
	return 100, nil
}
