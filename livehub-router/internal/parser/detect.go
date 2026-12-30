package parser

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// shareURLPattern extracts ASCII http(s) URLs from share text. Chinese
// characters, full-width punctuation, emoji and brackets are deliberately not
// URL characters so a link glued to trailing text (for example
// "https://xhslink.com/a/abc复制" or "https://...【标题】") is not swallowed.
var shareURLPattern = regexp.MustCompile(`https?://[A-Za-z0-9._~:/?#\[\]@!$&'()*+,;=%\-]+`)

const urlTrimCutset = ".,;:!?)]}'\"、，。；：！？）】」』"

// ExtractShareURLs finds and normalizes every http(s) URL in raw share text.
func ExtractShareURLs(rawText string) []string {
	matches := shareURLPattern.FindAllString(rawText, -1)
	if len(matches) == 0 {
		return nil
	}
	result := make([]string, 0, len(matches))
	seen := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		match = strings.TrimRight(match, urlTrimCutset)
		if match == "" {
			continue
		}
		parsed, err := url.Parse(match)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			continue
		}
		normalized := parsed.String()
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	return result
}

// ExtractShareURL finds and normalizes the first share link inside raw text.
func ExtractShareURL(rawText string) (string, error) {
	urls := ExtractShareURLs(rawText)
	if len(urls) == 0 {
		return "", fmt.Errorf("未在文本中找到有效链接")
	}
	return urls[0], nil
}

// ResolveShareURL picks the first URL in rawText understood by parsers. This
// lets share texts that contain several links skip an unrelated URL instead of
// failing before reaching the actual platform link.
func ResolveShareURL(rawText string, parsers []Parser) (string, Parser, error) {
	candidates := ExtractShareURLs(rawText)
	if len(candidates) == 0 {
		return "", nil, fmt.Errorf("未在文本中找到有效链接")
	}
	for _, candidate := range candidates {
		selected, err := Detect(candidate, parsers)
		if err == nil {
			return candidate, selected, nil
		}
	}
	return "", nil, fmt.Errorf("%w: 未匹配任何平台链接", ErrUnsupportedPlatform)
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
