package ozon

import (
	"net/http"
	"time"

	"backend/internal/infra"
)

type Client struct {
	logger   *infra.Logger
	pointApi string
	client   *http.Client
}

func NewClient(logger *infra.Logger, cfg *infra.Config) *Client {
	client := &http.Client{Timeout: time.Second * 5}
	return &Client{logger: logger, pointApi: cfg.OzonPointApi, client: client}
}
