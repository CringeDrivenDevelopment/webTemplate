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

func (s *Service) GetReport(ctx context.Context, space models.Report) (models.ReportResult, error) {
	optimalRent, err := s.GetOptimalRent(ctx, space)
	if err != nil {
		return models.ReportResult{}, err
	}
	pointInfoWB, errWB := s.wbService.GetWBReport(ctx, space)
	if errWB != nil {
		return models.ReportResult{}, err
	}
	pointInfoWB.Reward -= optimalRent
	pointInfoOzon, errOzon := s.ozonService.GetOzonReport(ctx, space)
	if errOzon != nil {
		return models.ReportResult{}, err
	}

	resp := models.ReportResult{
		Recomendations: make([]string, 0),
	}
	if pointInfoWB.SubsidySize > 0 {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("WB дает субсидию в размере %d тысяч рублей в этом районе — повышенная привлекательность", pointInfoWB.SubsidySize))
	}
	if pointInfoOzon.SubsidySize > 0 {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Ozon дает субсидию в размере %d тысяч рублей в этом районе — повышенная привлекательность", pointInfoOzon.SubsidySize))
	}
	if space.Rent/optimalRent*100 > 105 {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Стоимость выше рынка на %d — можно торговаться", space.Rent/optimalRent*100-100))
	}
	if pointInfoWB.CannotOpen && !pointInfoOzon.CannotOpen {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Можно открыть Ozon, но нельзя WB"))
	} else if !pointInfoWB.CannotOpen && pointInfoOzon.CannotOpen {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Можно открыть WB, но нельзя Ozon"))
	}
	if pointInfoWB.SmallArea && !pointInfoOzon.SmallArea && !pointInfoOzon.CannotOpen {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Площадь %d м² — подходит для Ozon, но  мала для WB", space.Area))
	} else if pointInfoOzon.SmallArea && !pointInfoWB.SmallArea && !pointInfoWB.CannotOpen {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Площадь %d м² — подходит для WB, но  мала для Ozon", space.Area))
	} else if pointInfoWB.SmallArea && pointInfoOzon.SmallArea {
		resp.Recomendations = append(resp.Recomendations, fmt.Sprintf("Площадь %d м² — мала и для WB, и для Ozon, нужно найти площадь побольше"))
	}
	resp.WBResult = models.WB{
		Profit:    pointInfoWB.Profit,
		Reward:    pointInfoWB.Reward,
		CanOpen:   !pointInfoWB.CannotOpen,
		SmallArea: pointInfoWB.SmallArea,
		Turnover:  pointInfoWB.Turnover,
		Score:     0,
	}
	resp.OptimalRent = optimalRent
	resp.OzonResult = models.Ozon{
		Profit:    pointInfoOzon.Profit,
		Reward:    pointInfoOzon.Reward,
		CanOpen:   !pointInfoOzon.CannotOpen,
		SmallArea: pointInfoOzon.SmallArea,
		Turnover:  pointInfoOzon.Turnover,
		Score:     0,
	}
	return resp, nil
}
func (s *Service) GetOptimalRent(ctx context.Context, space models.Report) (int, error) {
	return 100, nil
}
func (s *Service) GetOzonReport(ctx context.Context, space models.Report) (models.OzonResult, error) {

}
