package parser

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	maxUpstreamBody  = 8 << 20 // 8 MiB: raw Douyin payloads can be large.
	defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) " +
		"AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
)

// HTTPDoer is implemented by *http.Client and by test doubles.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// joinEndpoint combines a base URL with an endpoint path. When the configured
// base already ends with the path (for example an operator pasted the full
// /getXhsPicUrl URL), it is used as-is instead of being suffixed twice.
func joinEndpoint(base, path string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(base))
	if err != nil {
		return "", fmt.Errorf("invalid upstream URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("upstream URL must use http or https")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("upstream URL must include a host")
	}
	if path == "" {
		return parsed.String(), nil
	}
	if strings.HasSuffix(strings.TrimSuffix(parsed.Path, "/"), strings.TrimSuffix(path, "/")) {
		return parsed.String(), nil
	}
	reference, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("invalid upstream path %q: %w", path, err)
	}
	return parsed.ResolveReference(reference).String(), nil
}

func readLimitedBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamBody+1))
	if err != nil {
		return nil, fmt.Errorf("read upstream response: %w", err)
	}
	if len(body) > maxUpstreamBody {
		return nil, fmt.Errorf("upstream response exceeds %d bytes", maxUpstreamBody)
	}
	return body, nil
}

func ensureSuccess(resp *http.Response, body []byte) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	detail := errorMessage(body)
	if detail == "" {
		detail = strings.TrimSpace(http.StatusText(resp.StatusCode))
	}
	return fmt.Errorf("upstream returned %s: %s", resp.Status, detail)
}

// errorMessage digs the human readable part out of common upstream error
// envelopes without failing on arbitrary payloads.
func errorMessage(body []byte) string {
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		text := strings.TrimSpace(string(body))
		if len(text) > 300 {
			text = text[:300]
		}
		return text
	}
	return extractErrorMessage(root)
}

func extractErrorMessage(root map[string]any) string {
	if value, ok := root["error"]; ok && value != nil {
		switch typed := value.(type) {
		case string:
			return typed
		case map[string]any:
			if message := firstString(typed, "message", "msg", "detail", "reason"); message != "" {
				return message
			}
		}
	}
	if detail, ok := root["detail"].(map[string]any); ok {
		if message := firstString(detail, "message", "msg", "detail"); message != "" {
			return message
		}
	}
	if message := firstString(root, "message", "msg", "error_msg"); message != "" {
		return message
	}
	return ""
}

// normalizeMediaURL upgrades known CDN URLs to HTTPS. Some XHS Live Photo
// motion URLs are emitted as http:// even though the same host serves https,
// and macOS App Transport Security blocks plain HTTP by default.
func normalizeMediaURL(raw string) string {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "http" || parsed.Host == "" {
		return raw
	}
	host := strings.ToLower(parsed.Hostname())
	for _, domain := range []string{
		"xhscdn.com", "xiaohongshu.com",
		"douyinpic.com", "douyinvod.com", "douyin.com", "snssdk.com",
	} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			parsed.Scheme = "https"
			return parsed.String()
		}
	}
	return raw
}

// xhsHeaders are forwarded to the macOS downloader. Accept is intentionally
// omitted so the downloader can negotiate a PhotoKit-friendly image format.
func xhsHeaders() map[string]string {
	return map[string]string{
		"User-Agent": defaultUserAgent,
		"Referer":    "https://www.xiaohongshu.com/",
	}
}

func douyinHeaders() map[string]string {
	return map[string]string{
		"User-Agent": defaultUserAgent,
		"Referer":    "https://www.douyin.com/",
	}
}
