package yandex

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/bytedance/sonic"
)

func (s *Service) marshal(val interface{}) (string, error) {
	b, err := sonic.Marshal(val)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// execute sends the request and unmarshals response into val (val must be a pointer).
func (s *Service) execute(ctx context.Context, body, path, method string, val interface{}) error {
	req, err := http.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
	if err != nil {
		return err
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
		return err
	}

	// helpful for debugging non-200 responses
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}

	// read body bytes (support gzip if server sent it)
	var reader = resp.Body
	enc := strings.ToLower(resp.Header.Get("Content-Encoding"))
	if enc == "gzip" {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to create gzip reader: %w", err)
		}
		reader = gz
	}

	bytes, err := io.ReadAll(reader)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}

	// sonic.Unmarshal expects a pointer to concrete value (val should already be pointer)
	if err := sonic.Unmarshal(bytes, val); err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}

	if err := reader.Close(); err != nil {
		return err
	}

	if err := resp.Body.Close(); err != nil {
		return err
	}

	return nil
}
