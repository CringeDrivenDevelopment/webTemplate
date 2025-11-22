package dto

import "backend/pkg/utils"

type ReportData struct {
	Latitude  float64 `json:"latitude" example:"55.774102" doc:"space latitude"`
	Longitude float64 `json:"longitude" example:"37.576834" doc:"space longitude"`
	Area      int     `json:"area" example:"70" doc:"area space"`
	/*Rent      int     `json:"rent" example:"40" doc:"rent space"` */
}

func (dto ReportData) Validate() error {
	if dto.Area < 1 {
		return utils.ErrInvalidArea
	}
	/*if dto.Rent < 1 {
		return utils.ErrInvalidRent
	}*/
	return nil
}

type WB struct {
	Profit          int
	Reward          int
	CanOpen         bool
	Score           float64
	SmallArea       bool
	Recommendations []string
}
type Ozon struct {
	Profit          int
	Reward          int
	CanOpen         bool
	Score           float64
	SmallArea       bool
	Recommendations []string
}
type Report struct {
	WB          WB
	Ozon        Ozon
	OptimalRent int
}
