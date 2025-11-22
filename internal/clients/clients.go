package clients

import "backend/internal/models"

type WBClient interface {
	GetWBTurnover(space models.Report) (int, error)
	GetWBPointInfo(args models.PointInfoData) (models.PointInfoResult, error)
	GetWBCheckPoint(space models.Report) (bool, error)
	GetWBReport(space models.Report) (models.WBResult, error)
}
type OzonClient interface {
	GetOzonReport(space models.Report) (models.OzonResult, error)
}
type YandexClient interface {
	Building(data models.Report) (models.YandexResult, error)
}
