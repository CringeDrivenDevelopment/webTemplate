package models

type Report struct {
	Longitute   float64
	Latitude    float64
	Area        int
	Rent        int
	OptimalRent int
}
type WB struct {
	Profit    int
	Reward    int
	CanOpen   bool
	SmallArea bool
	Turnover  int
	Score     float64
}
type Ozon struct {
	Profit    int
	Reward    int
	CanOpen   bool
	SmallArea bool
	Turnover  int
	Score     float64
}
type ReportResult struct {
	WBResult       WB
	OzonResult     Ozon
	OptimalRent    int
	Recomendations []string
}
type WBResult struct {
	PointInfoResult
	Turnover   int
	CannotOpen bool
	SmallArea  bool
}
type OzonPointInfo struct {
}
type OzonResult struct {
	OzonPointInfo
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
