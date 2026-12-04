// Package netget provides the bounded HTTP reads shared by source adapters.
package netget

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func IsHTTP(u *url.URL) bool {
	return u != nil && u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https")
}

func Read(r io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("响应超过 %d 字节", limit)
	}
	return body, nil
}

func Get(ctx context.Context, client *http.Client, address, agent string, limit int64) ([]byte, *url.URL, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, err
	}
	if !IsHTTP(req.URL) {
		return nil, nil, fmt.Errorf("需要 HTTP 或 HTTPS 地址")
	}
	if agent != "" {
		req.Header.Set("User-Agent", agent)
	}
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	final := req.URL
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL
	}
	body, err := Read(resp.Body, limit)
	return body, final, err
}
