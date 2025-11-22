package report

import (
	"context"
	"fmt"

	"backend/internal/models"
	"backend/pkg/utils"
)

func (s *Service) GetReport(ctx context.Context, space models.Report) (models.ReportResult, error) {
	optimalRent, err := s.GetOptimalRent(ctx, space)
	if err != nil {
		return models.ReportResult{}, err
	}
	pointInfoWB, err := s.wbClient.GetWBReport(space)
	if err != nil {
		return models.ReportResult{}, err
	}
	pointInfoWB.Reward -= optimalRent
	pointInfoOzon, err := s.ozonClient.GetOzonReport(space)
	if err != nil {
		return models.ReportResult{}, err
	}
	pointInfoOzon.Turnover = int(float64(pointInfoWB.Turnover) * 0.64)
	resp := models.ReportResult{
		WBResult: models.WB{
			Recomendations: make([]string, 0),
		},
		OzonResult: models.Ozon{
			Recomendations: make([]string, 0),
		},
	}

	if pointInfoWB.SubsidySize > 0 {
		resp.WBResult.Recomendations = append(resp.WBResult.Recomendations, fmt.Sprintf("WB дает субсидию в размере %d рублей в этом районе — повышенная привлекательность", pointInfoWB.SubsidySize))
	}
	if pointInfoOzon.FlexSupport != nil {
		resp.OzonResult.Recomendations = append(resp.OzonResult.Recomendations, utils.OzonSupport(pointInfoOzon)...)
	}
	if space.Rent/optimalRent*100 > 105 {
		resp.WBResult.Recomendations = append(resp.WBResult.Recomendations, fmt.Sprintf("Стоимость выше рынка на %d — можно торговаться", space.Rent/optimalRent*100-100))
		resp.OzonResult.Recomendations = append(resp.OzonResult.Recomendations, fmt.Sprintf("Стоимость выше рынка на %d — можно торговаться", space.Rent/optimalRent*100-100))
	}
	if pointInfoWB.CannotOpen && !pointInfoOzon.CannotOpen {
		resp.OzonResult.Recomendations = append(resp.OzonResult.Recomendations, "Можно открыть Ozon, но нельзя WB")
	} else if !pointInfoWB.CannotOpen && pointInfoOzon.CannotOpen {
		resp.WBResult.Recomendations = append(resp.WBResult.Recomendations, "Можно открыть WB, но нельзя Ozon")
	}
	switch {
	case pointInfoWB.SmallArea && !pointInfoOzon.SmallArea && !pointInfoOzon.CannotOpen:
		resp.OzonResult.Recomendations = append(resp.OzonResult.Recomendations, fmt.Sprintf("Площадь %d м² — подходит для Ozon, но  мала для WB", space.Area))
	case pointInfoOzon.SmallArea && !pointInfoWB.SmallArea && !pointInfoWB.CannotOpen:
		resp.WBResult.Recomendations = append(resp.WBResult.Recomendations, fmt.Sprintf("Площадь %d м² — подходит для WB, но  мала для Ozon", space.Area))
	case pointInfoWB.SmallArea && pointInfoOzon.SmallArea:
		resp.WBResult.Recomendations = append(resp.WBResult.Recomendations, fmt.Sprintf("Площадь %d м² — мала и для WB, и для Ozon, нужно найти площадь побольше", space.Area))
		resp.OzonResult.Recomendations = append(resp.OzonResult.Recomendations, fmt.Sprintf("Площадь %d м² — мала и для WB, и для Ozon, нужно найти площадь побольше", space.Area))
	}
	resp.WBResult = models.WB{
		Profit:    pointInfoWB.Profit,
		Reward:    pointInfoWB.Reward,
		CanOpen:   !pointInfoWB.CannotOpen,
		SmallArea: pointInfoWB.SmallArea,
		Turnover:  pointInfoWB.Turnover,
	}
	resp.OptimalRent = optimalRent
	resp.WBResult.Score = utils.WBScore(optimalRent, pointInfoWB)
	resp.OzonResult = models.Ozon{
		Profit:    pointInfoOzon.Turnover * pointInfoOzon.Percent,
		Reward:    pointInfoOzon.Turnover*pointInfoOzon.Percent - optimalRent,
		CanOpen:   !pointInfoOzon.CannotOpen,
		SmallArea: pointInfoOzon.SmallArea,
		Turnover:  pointInfoOzon.Turnover,
	}
	resp.OzonResult.Score = utils.OzonScore(optimalRent, pointInfoOzon)

	return resp, nil
}

func (s *Service) GetOptimalRent(ctx context.Context, space models.Report) (int, error) {
	return 100, nil
}
