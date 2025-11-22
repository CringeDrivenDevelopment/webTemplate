package wb

import (
	"net/http"
	"time"

	"backend/internal/infra"
)

type Client struct {
	logger        *infra.Logger
	client        *http.Client
	turnoverApi   string
	checkPointApi string
	pointInfoApi  string
}

func NewClient(logger *infra.Logger, cfg *infra.Config) *Client {
	client := &http.Client{
		Timeout: time.Second * 5,
	}
	return &Client{logger: logger, turnoverApi: cfg.WBTurnoverApi, checkPointApi: cfg.WBCheckPointApi, pointInfoApi: cfg.WBPointInfoApi, client: client}
}
