package wb

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"backend/internal/models"
)

func (s *Client) GetWBTurnover(space models.Report) (int, error) {
	url := fmt.Sprintf("%s?point.longitude=%f&point.latitude=%f&area=%d", s.turnoverApi, space.Longitute, space.Latitude, space.Area)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := s.client.Do(req)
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

func (s *Client) GetWBPointInfo(args models.PointInfoData) (models.PointInfoResult, error) {
	url := fmt.Sprintf("%s?point.longitude=%f&point.latitude=%f&area=%d&turnover=%d&rent=%d&salary=0&other_expensive=0", s.pointInfoApi, args.Longitute, args.Latitude, args.Area, args.Turnover, args.Rent)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return models.PointInfoResult{}, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return models.PointInfoResult{}, err
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			s.logger.Errorf("failed to close response body: %v", err)
		}
	}()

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
		Reward:      data.TariffsInfo[0].Profit,
	}
	if data.SubsidiesInfo != nil {
		res.SubsidySize = data.SubsidiesInfo[0].SubsidySize
	}
	return res, nil

}

func (s *Client) GetWBCheckPoint(space models.Report) (bool, error) {
	url := fmt.Sprintf("%s?point.longitude=%f&point.latitude=%f&area=%d", s.checkPointApi, space.Longitute, space.Latitude, space.Area)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	resp, err := s.client.Do(req)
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
func (s *Client) GetWBReport(space models.Report) (models.WBResult, error) {
	var err error
	turnover, err := s.GetWBTurnover(space)
	if err != nil {
		return models.WBResult{}, err
	}
	checkPoint, err := s.GetWBCheckPoint(space)
	if err != nil {
		return models.WBResult{}, err
	}
	if !checkPoint {
		return models.WBResult{CannotOpen: true}, nil
	}

	pointInfo, err := s.GetWBPointInfo(models.PointInfoData{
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
