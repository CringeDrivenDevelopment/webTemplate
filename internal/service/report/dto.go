package report

type TurnoverData struct {
	TurnoverYearPrediction       []int `json:"turnover_year_prediction"`
	PredictionRelativeFirstMonth int   `json:"prediction_relative_first_month"`
}
type PointInfo struct {
	AreaInfo      AreaInfo      `json:"area_info"`
	TariffsInfo   []TariffInfo  `json:"tariffs_info"`
	SubsidiesInfo []SubsidyInfo `json:"subsidies_info"`
}

type AreaInfo struct {
	MinArea int `json:"min_area"`
}

type TariffInfo struct {
	BaseTariff  float64 `json:"base_tariff"`
	BonusTariff float64 `json:"bonus_tariff"`
	TotalTariff float64 `json:"total_tariff"`
	Profit      int     `json:"profit"`
	Reward      int     `json:"reward"`
}

type SubsidyInfo struct {
	SubsidySize int `json:"subsidy_size"`
}

type CheckPoint struct {
	CanOpen bool `json:"can_open"`
}
