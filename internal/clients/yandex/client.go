package yandex

import (
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	sk         string
	cookie     string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		sk:     "sa9a1bd17db4344578e0d64fd0e1b5a82",
		cookie: "skid=6306990961763803409",
	}
}
