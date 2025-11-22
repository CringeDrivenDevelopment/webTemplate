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
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		// chromedp.Headless,
		// chromedp.DisableGPU,
		// Additional stealth options
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		// chromedp.Flag("disable-extensions", true),
		// chromedp.Flag("disable-plugins", true),
		// chromedp.Flag("no-sandbox", true),
		// chromedp.Flag("disable-setuid-sandbox", true),
		// chromedp.Flag("disable-dev-shm-usage", true),
		// chromedp.Flag("disable-web-security", false),
		// chromedp.Flag("allow-running-insecure-content", false),
		// chromedp.Flag("disable-background-timer-throttling", true),
		// chromedp.Flag("disable-backgrounding-occluded-windows", true),
		// chromedp.Flag("disable-renderer-backgrounding", true),
		// chromedp.Flag("disable-features", "site-per-process,TranslateUI,BlinkGenPropertyTrees"),
		chromedp.Flag("disable-ipc-flooding-protection", true),
		chromedp.Flag("enable-automation", false),
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36"),
	)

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
