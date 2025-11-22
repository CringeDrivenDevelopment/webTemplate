package yandex

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/bytedance/sonic"
)

func (s *Service) marshal(val interface{}) (string, error) {
	bytes, err := sonic.Marshal(val)
	if err != nil {
		return "", err
	}

	return string(bytes), nil
}

func (s *Service) unmarshal(body io.ReadCloser, val interface{}) error {
	gzReader, err := gzip.NewReader(body)
	if err != nil {
		return err
	}

	bytes, err := io.ReadAll(gzReader)
	if err != nil {
		return err
	}

	if err := sonic.Unmarshal(bytes, &val); err != nil {
		return err
	}

	if err := gzReader.Close(); err != nil {
		return err
	}

	return nil
}

func (s *Service) execute(ctx context.Context, body, path, method string, val interface{}) error {
	req, err := http.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "*/*")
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
	req.Header.Set("sk", "s92edcacbe372b56526a317a6fcebad7e") // TODO: CHANGE
	req.Header.Set("Cookie", "bh=EiciQ2hyb21pdW0iO3Y9IjE0MSIsICJOb3Q/QV9CcmFuZCI7dj0iOCIqAj8wOgcibWFjT1MiYJKthskGaiHcytG2Abvxn6sE+taGzAjS0e3rA/y5r/8H3/33swvzgQI=; _yasc=zB8UBo3WATByTX0FdRHTJT/rcoMdSz9xuyIPhoYeA2lBx35ZASV+6bGnfN5Em0Y4GA==; i=XU+TSDbV4Sy4DIQ1PWXKmvkRzw3VKRahGcQ5lObC7Z6RzxPpFHTXjVGSI1hTX9yNLlyiHQY0+8DdmYqToF55gW5y7EU=; yandexuid=2036675761763808914; yashr=97201531763808914; skid=2087704621763808915; visits=1763808915-1763808915-1763808915; pi_exp=pi_user; yp=1764413716.szm.2:1710x1112:1053x1004")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}

	if err := s.unmarshal(resp.Body, val); err != nil {
		return err
	}

	if err := resp.Body.Close(); err != nil {
		return err
	}

	return nil
}
