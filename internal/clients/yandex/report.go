package yandex

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/bytedance/sonic"

	"backend/internal/models"
)

func (s *Client) Building(data models.Report) (models.YandexResult, error) {
	body := YandexMapBuildingRequest{
		Params: make([]struct {
			Lat         float64 `json:"lat" example:"55.76882877845294"`
			Lng         float64 `json:"lng" example:"37.59213967390482"`
			CountryCode string  `json:"countryCode" example:"RU"`
		}, 0),
		Path: "https://logistics.market.yandex.ru/api/resolve/?r=tpl%2Fpartner%2FgetTplPartnerPointAvailability%3AgetTplPartnerPointAvailability",
	}
	body.Params = append(body.Params, struct {
		Lat         float64 `json:"lat" example:"55.76882877845294"`
		Lng         float64 `json:"lng" example:"37.59213967390482"`
		CountryCode string  `json:"countryCode" example:"RU"`
	}{Lat: data.Latitude, Lng: data.Longitute, CountryCode: "RU"})

	b, err := sonic.Marshal(body)
	if err != nil {
		return models.YandexResult{}, err
	}

	req, err := http.NewRequest(http.MethodGet,
		"https://logistics.market.yandex.ru/api/resolve/?r=tpl%2Fpartner%2FgetTplPartnerPointAvailability%3AgetTplPartnerPointAvailability",
		strings.NewReader(string(b)))
	if err != nil {
		return models.YandexResult{}, err
	}
	// Basic headers (mirror what worked for curl)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	// If you remove/omit Accept-Encoding, Go may handle gzip automatically.
	// We're explicitly supporting gzip below if the server sets it.
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Origin", "https://logistics.market.yandex.ru")
	req.Header.Set("Referer", "https://logistics.market.yandex.ru/tpl-partner/brand-map")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36")
	req.Header.Set("X-Market-Core-Service", "<UNKNOWN>")
	req.Header.Set("sec-ch-ua", "\"Chromium\";v=\"141\", \"Not?A_Brand\";v=\"8\"")
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", "\"macOS\"")

	// sk and cookie passed from NewService, do not include prefix "Cookie:" in value
	if s.sk != "" {
		req.Header.Set("sk", s.sk)
	}
	if s.cookie != "" {
		req.Header.Set("Cookie", s.cookie)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return models.YandexResult{}, err
	}

	// helpful for debugging non-200 responses
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return models.YandexResult{}, err
		}
		return models.YandexResult{}, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}

	// read body bytes (support gzip if server sent it)
	reader := resp.Body
	enc := strings.ToLower(resp.Header.Get("Content-Encoding"))
	if enc == "gzip" {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return models.YandexResult{}, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		reader = gz
	}

	bytes, err := io.ReadAll(reader)
	if err != nil {
		return models.YandexResult{}, fmt.Errorf("read body: %w", err)
	}
	var respData YandexMapBuildingResponse
	// sonic.Unmarshal expects a pointer to concrete value (val should already be pointer)
	if err := sonic.Unmarshal(bytes, &respData); err != nil {
		return models.YandexResult{}, fmt.Errorf("unmarshal response: %w", err)
	}

	if err := reader.Close(); err != nil {
		return models.YandexResult{}, err
	}

	if err := resp.Body.Close(); err != nil {
		return models.YandexResult{}, err
	}

	return models.YandexResult{}, nil
}
