package parser

import (
	"encoding/json"
	"strconv"
	"strings"
)

// mapValue returns m[key] when it is a JSON object.
func mapValue(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	value, ok := m[key].(map[string]any)
	if !ok {
		return nil
	}
	return value
}

// sliceValue returns m[key] when it is a JSON array.
func sliceValue(value any) []any {
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	return items
}

// firstString returns the first non-empty string (or numeric) value.
func firstString(m map[string]any, keys ...string) string {
	for _, key := range keys {
		switch typed := m[key].(type) {
		case string:
			if value := strings.TrimSpace(typed); value != "" {
				return value
			}
		case json.Number:
			return typed.String()
		}
	}
	return ""
}

// extractAuthor finds the creator nickname across the response shapes returned
// by the XHS and dtk services. Root author strings, nested author/user objects
// and common snake_case/camelCase aliases are all accepted.
func extractAuthor(roots ...map[string]any) string {
	for _, root := range roots {
		if author := authorFromMap(root, 0); author != "" {
			return author
		}
	}
	return ""
}

func authorFromMap(m map[string]any, depth int) string {
	if m == nil || depth > 3 {
		return ""
	}
	for _, key := range []string{
		"authorName", "author_name", "nickname", "nickName", "nick_name",
		"userName", "user_name",
	} {
		if value := firstString(m, key); value != "" {
			return value
		}
	}
	if value := firstString(m, "author"); value != "" {
		return value
	}

	// Nested objects such as author.nickname or user.nick_name.
	for _, key := range []string{
		"author", "authorInfo", "author_info", "user", "userInfo", "user_info",
		"owner", "creator",
	} {
		nested := mapValue(m, key)
		if nested == nil {
			continue
		}
		if value := firstString(nested,
			"nickname", "nickName", "nick_name", "userName", "user_name",
			"name", "uniqueId", "unique_id",
		); value != "" {
			return value
		}
	}

	// Wrapped payloads: dtk data/aweme_detail/raw, XHS note/noteInfo, etc.
	for _, key := range []string{
		"data", "aweme_detail", "raw", "note", "noteInfo", "note_info", "info",
	} {
		if nested := mapValue(m, key); nested != nil {
			if value := authorFromMap(nested, depth+1); value != "" {
				return value
			}
		}
	}
	return ""
}

// numberValue converts the numeric representations produced by encoding/json.
func numberValue(value any) float64 {
	switch typed := value.(type) {
	case json.Number:
		number, err := typed.Float64()
		if err != nil {
			return -1
		}
		return number
	case float64:
		return typed
	case float32:
		return float64(typed)
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case string:
		number, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		if err != nil {
			return -1
		}
		return number
	default:
		return -1
	}
}

// urlsFromValue walks the common CDN shapes used by Douyin:
// "https://...", ["https://..."], {url_list: [...]}, {play_addr: {url_list: [...]}}.
func urlsFromValue(value any, depth int) []string {
	if depth > 5 {
		return nil
	}
	switch typed := value.(type) {
	case string:
		if strings.HasPrefix(typed, "http://") || strings.HasPrefix(typed, "https://") {
			return []string{typed}
		}
	case []string:
		return typed
	case []any:
		var urls []string
		for _, item := range typed {
			urls = append(urls, urlsFromValue(item, depth+1)...)
		}
		return urls
	case map[string]any:
		for _, key := range []string{
			"url_list", "UrlList", "urlList",
			"play_addr", "PlayAddr", "playAddr",
			"download_addr", "downloadAddr",
			"url", "Url", "urls", "Urls", "src",
		} {
			if nested, ok := typed[key]; ok {
				if urls := urlsFromValue(nested, depth+1); len(urls) > 0 {
					return urls
				}
			}
		}
	}
	return nil
}

// stringSlice flattens a JSON value into all HTTP(S) URLs it contains.
func stringSlice(value any) []string {
	return dedupeStrings(urlsFromValue(value, 0))
}

// firstURLFrom returns the first URL found under any of the given keys,
// preferring HTTPS because some CDNs return an insecure mirror first.
func firstURLFrom(m map[string]any, keys ...string) string {
	for _, key := range keys {
		urls := urlsFromValue(m[key], 0)
		if len(urls) == 0 {
			continue
		}
		for _, candidate := range urls {
			if strings.HasPrefix(candidate, "https://") {
				return candidate
			}
		}
		return urls[0]
	}
	return ""
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
