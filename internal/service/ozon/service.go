package ozon

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/pkg/errors"

	"github.com/CringeDrivenDevelopment/webTemplate/internal/infra"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/dto"
)

type Service struct {
	cfg *infra.Config
}

func NewService(cfg *infra.Config) *Service {
	return &Service{cfg: cfg}
}

func (s *Service) Scrape(ctx context.Context, lat, lon float64) (dto.CreationAvailabilityResponse, error) {
	opts := []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Headless,
		chromedp.DisableGPU,
	}

	allocCtx, cancel := chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()

	remoteCtx, cancel := chromedp.NewRemoteAllocator(allocCtx, s.cfg.BrowserlessURL)
	defer cancel()

	taskCtx, cancel := chromedp.NewContext(remoteCtx)
	defer cancel()

	var res dto.CreationAvailabilityResponse
	var wg sync.WaitGroup
	wg.Add(1)

	done := make(chan struct{})

	chromedp.ListenTarget(taskCtx, func(ev interface{}) {
		if resp, ok := ev.(*network.EventResponseReceived); ok {
			if strings.HasPrefix(resp.Response.URL, "https://pvz-map.ozon.ru/api/task/creation-availability") {
				go func() {
					defer wg.Done()
					body, err := network.GetResponseBody(resp.RequestID).Do(taskCtx)
					if err != nil {
						log.Printf("Failed to get response body: %v", err)
						return
					}
					if err := json.Unmarshal(body, &res); err != nil {
						log.Printf("Failed to unmarshal response body: %v", err)
						return
					}
					close(done)
				}()
			}
		}
	})

	url := fmt.Sprintf("https://pvz-map.ozon.ru/?__rr=3&abt_att=2&z=18&lat=%f&lon=%f&open=1", lat, lon)
	if err := chromedp.Run(taskCtx,
		network.Enable(),
		chromedp.Navigate(url),
	); err != nil {
		return dto.CreationAvailabilityResponse{}, errors.Wrap(err, "failed to navigate")
	}

	timeout := time.After(5 * time.Second)

	select {
	case <-done:
		// success
	case <-timeout:
		return dto.CreationAvailabilityResponse{}, errors.New("timed out waiting for response")
	case <-taskCtx.Done():
		return dto.CreationAvailabilityResponse{}, taskCtx.Err()
	}

	wg.Wait()

	return res, nil
}
