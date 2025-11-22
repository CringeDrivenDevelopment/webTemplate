package models

type Report struct {
	Longitute   float64
	Latitude    float64
	Area        int
	Rent        int
	OptimalRent int
}
type WB struct {
	Profit         int
	Reward         int
	CanOpen        bool
	SmallArea      bool
	Turnover       int
	Score          float64
	Recomendations []string
}
type Ozon struct {
	Profit         int
	Reward         int
	CanOpen        bool
	SmallArea      bool
	Turnover       int
	Score          float64
	Recomendations []string
}
type ReportResult struct {
	WBResult    WB
	OzonResult  Ozon
	OptimalRent int
}
type WBResult struct {
	PointInfoResult
	Turnover   int
	CannotOpen bool
	SmallArea  bool
}

type OzonResult struct {
	FlexSupport []struct {
		Support    int
		FlexMinGmv []struct {
			For    int
			MinGmv int
		}
		TotalSupport int
	}
	Percent    int
	Turnover   int
	CannotOpen bool
	SmallArea  bool
}
type PointInfoResult struct {
	MinArea     int
	Tariff      float64
	BonusTariff float64
	Profit      int
	Reward      int
	SubsidySize int
}
type PointInfoData struct {
	Report
	Turnover int
	Rent     int
}
type YandexResult struct {
}
