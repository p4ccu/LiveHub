package parser

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// shareURLPattern extracts the first http(s) URL from the marketing text that
// iOS Shortcuts receives from the share sheet. Chinese punctuation commonly
// follows the link, so it is excluded from the match.
var shareURLPattern = regexp.MustCompile(`https?://[^\s<>"'，。！？、；：）】》」』]+`)

// ExtractShareURL finds and normalizes the share link inside raw share text.
func ExtractShareURL(rawText string) (string, error) {
	match := shareURLPattern.FindString(rawText)
	if match == "" {
		return "", fmt.Errorf("未在文本中找到有效链接")
	}
	match = strings.TrimRight(match, ".,;:!?、，。；：！？）】」』\"'")
	parsed, err := url.Parse(match)
	if err != nil {
		return "", fmt.Errorf("链接格式无效: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("链接必须使用 http 或 https")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("链接缺少域名")
	}
	return parsed.String(), nil
}

// Detect returns the first parser that understands the link.
func Detect(link string, parsers []Parser) (Parser, error) {
	parsed, err := url.Parse(link)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupportedPlatform, err)
	}
	for _, candidate := range parsers {
		if candidate.Match(parsed) {
			return candidate, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrUnsupportedPlatform, parsed.Hostname())
}

// hostMatches reports whether host is domain or one of its subdomains.
func hostMatches(host, domain string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return host == domain || strings.HasSuffix(host, "."+domain)
}
