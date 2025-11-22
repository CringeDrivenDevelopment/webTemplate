package ozon

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"backend/internal/models"
)

const MIN_OZON_AREA = 20

func (s *Client) GetOzonReport(space models.Report) (models.OzonResult, error) {
	if space.Area < MIN_OZON_AREA {
		return models.OzonResult{SmallArea: true}, nil
	}
	url := fmt.Sprintf("%s?location.lat=%f&location.lon=%f&layer=PvzGroup&withNearestPoints=true", s.pointApi, space.Longitute, space.Latitude)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return models.OzonResult{}, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return models.OzonResult{}, err
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			s.logger.Errorf("failed to close response body: %v", err)
		}
	}()
	var data PointInfo

	d, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.OzonResult{}, err
	}
	s.logger.Infof("body %s", string(d))
	err = json.Unmarshal(d, &data)
	if err != nil {
		return models.OzonResult{}, err
	}
	if !data.Allowed {
		return models.OzonResult{CannotOpen: true}, nil
	}
	s.logger.Infof("report data: %+v", data)
	res := models.OzonResult{
		Percent: data.DiffTariffs.MaxBrand.Now.Percent,
	}
	if data.Tariffs.Mb.FlexSupport != nil {
		res.FlexSupport = make([]struct {
			Support    int
			FlexMinGmv []struct {
				For    int
				MinGmv int
			}
			TotalSupport int
		}, 0)
		for _, sup := range data.Tariffs.Mb.FlexSupport {
			flexMinGmv := make([]struct {
				For    int
				MinGmv int
			}, 0)
			for _, flex := range sup.FlexMinGmv {
				flexMinGmv = append(flexMinGmv, struct {
					For    int
					MinGmv int
				}{For: flex.For, MinGmv: flex.MinGmv})
			}
			res.FlexSupport = append(res.FlexSupport, struct {
				Support    int
				FlexMinGmv []struct {
					For    int
					MinGmv int
				}
				TotalSupport int
			}{Support: sup.Support, FlexMinGmv: flexMinGmv, TotalSupport: sup.TotalSupport})
		}
	}
	return res, nil

}
