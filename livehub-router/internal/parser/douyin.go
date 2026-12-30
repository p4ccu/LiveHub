package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

const defaultDouyinWaitSeconds = 10

// DouyinOptions configures the Evil0ctal/Douyin_TikTok_Download_API adapter.
type DouyinOptions struct {
	BaseURL string
	Path    string
	APIKey  string
	Minimal bool
	// WaitSeconds is the dtk 5.x long-poll window. An unset zero value (with
	// WaitSecondsSet=false) uses a safe default; WaitSecondsSet=true preserves an
	// explicit wait=0 so callers can avoid long-polling.
	WaitSeconds    int
	WaitSecondsSet bool
	// IncludeRaw asks dtk 5.x for the untouched aweme payload (Live Photo
	// motion URLs live there).
	IncludeRaw bool
	Client     HTTPDoer
}

// Douyin adapts dtk 5.x (GET /api/v1/douyin/video) and the classic v4 hybrid
// endpoint (GET /api/hybrid/video_data).
type Douyin struct {
	endpoint    string
	apiKey      string
	minimal     bool
	waitSeconds int
	includeRaw  bool
	client      HTTPDoer
}

// NewDouyin builds the adapter and validates its endpoint.
func NewDouyin(opts DouyinOptions) (*Douyin, error) {
	path := opts.Path
	if strings.TrimSpace(path) == "" {
		// A full endpoint URL (for example .../api/v1/douyin/video) already
		// carries its path; only bare base URLs get the default path.
		base, parseErr := url.Parse(strings.TrimSpace(opts.BaseURL))
		if parseErr != nil || strings.Trim(base.Path, "/") == "" {
			path = "/api/v1/douyin/video"
		}
	}
	endpoint, err := joinEndpoint(opts.BaseURL, path)
	if err != nil {
		return nil, err
	}
	client := opts.Client
	if client == nil {
		client = http.DefaultClient
	}
	waitSeconds := opts.WaitSeconds
	if waitSeconds == 0 && !opts.WaitSecondsSet {
		waitSeconds = defaultDouyinWaitSeconds
	}
	if waitSeconds < 0 {
		waitSeconds = 0
	}
	return &Douyin{
		endpoint:    endpoint,
		apiKey:      strings.TrimSpace(opts.APIKey),
		minimal:     opts.Minimal,
		waitSeconds: waitSeconds,
		includeRaw:  opts.IncludeRaw,
		client:      client,
	}, nil
}

// Platform implements Parser.
func (p *Douyin) Platform() string { return model.PlatformDouyin }

// Match implements Parser.
func (p *Douyin) Match(link *url.URL) bool {
	host := link.Hostname()
	return hostMatches(host, "douyin.com") ||
		hostMatches(host, "iesdouyin.com") ||
		hostMatches(host, "amemv.com")
}

// Parse implements Parser.
func (p *Douyin) Parse(ctx context.Context, shareURL string) (*Result, error) {
	endpoint, err := url.Parse(p.endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid douyin endpoint: %w", err)
	}
	query := endpoint.Query()
	query.Set("url", shareURL)
	query.Set("minimal", strconv.FormatBool(p.minimal))
	query.Set("wait", strconv.Itoa(p.waitSeconds))
	if p.includeRaw {
		query.Set("include_raw", "true")
	}
	endpoint.RawQuery = query.Encode()

	root, status, err := p.fetchJSON(ctx, endpoint.String())
	if err != nil {
		return nil, err
	}
	if err := upstreamFailure(root); err != nil {
		return nil, err
	}

	payload := root
	if data := mapValue(root, "data"); data != nil {
		payload = data
	}

	// dtk 5.x returns 202 with {task_id, state} when the long poll expires.
	if status == http.StatusAccepted {
		taskID := firstString(payload, "task_id")
		if taskID == "" {
			return nil, fmt.Errorf("douyin parser: accepted without task_id")
		}
		payload, err = p.waitForTask(ctx, taskID)
		if err != nil {
			return nil, err
		}
	}

	detail := payload
	if aweme := mapValue(payload, "aweme_detail"); aweme != nil {
		detail = aweme
	}

	title := firstString(detail, "title", "desc", "caption", "description")
	if title == "" {
		title = firstString(payload, "title", "desc", "caption", "description")
	}

	items := douyinItems(payload, detail)
	if len(items) == 0 {
		return nil, ErrNoMedia
	}

	return &Result{
		Platform: model.PlatformDouyin,
		Title:    title,
		Author:   extractAuthor(detail, payload),
		Items:    items,
		Headers:  douyinHeaders(),
	}, nil
}

func (p *Douyin) fetchJSON(ctx context.Context, endpoint string) (map[string]any, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("build douyin request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", defaultUserAgent)
	if p.apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+p.apiKey)
		request.Header.Set("X-API-Key", p.apiKey)
	}

	response, err := p.client.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("call douyin parser: %w", err)
	}
	body, err := readLimitedBody(response)
	if err != nil {
		return nil, response.StatusCode, err
	}
	if err := ensureSuccess(response, body); err != nil {
		return nil, response.StatusCode, err
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var root map[string]any
	if err := decoder.Decode(&root); err != nil {
		return nil, response.StatusCode, fmt.Errorf("decode douyin response: %w", err)
	}
	return root, response.StatusCode, nil
}

func (p *Douyin) tasksEndpoint(taskID string) (string, error) {
	parsed, err := url.Parse(p.endpoint)
	if err != nil {
		return "", fmt.Errorf("invalid douyin endpoint: %w", err)
	}
	const marker = "/api/v1/"
	if index := strings.Index(parsed.Path, marker); index >= 0 {
		parsed.Path = parsed.Path[:index] + marker + "tasks/" + url.PathEscape(taskID)
	} else {
		parsed.Path = marker + "tasks/" + url.PathEscape(taskID)
	}
	parsed.RawQuery = ""
	return parsed.String(), nil
}

// waitForTask polls GET /api/v1/tasks/{id} until done/failed or ctx expires.
func (p *Douyin) waitForTask(ctx context.Context, taskID string) (map[string]any, error) {
	endpoint, err := p.tasksEndpoint(taskID)
	if err != nil {
		return nil, err
	}

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		root, _, err := p.fetchJSON(ctx, endpoint)
		if err != nil {
			return nil, err
		}
		if err := upstreamFailure(root); err != nil {
			return nil, err
		}

		data := mapValue(root, "data")
		if data == nil {
			return nil, fmt.Errorf("douyin parser: task %s returned no data", taskID)
		}
		state := strings.ToLower(firstString(data, "state"))
		switch state {
		case "done":
			result := mapValue(data, "data")
			if result == nil {
				return nil, fmt.Errorf("douyin parser: task %s finished without a result", taskID)
			}
			return result, nil
		case "failed":
			if taskError := mapValue(data, "error"); taskError != nil {
				return nil, fmt.Errorf("douyin parser: task failed: %s",
					firstString(taskError, "message", "code"))
			}
			return nil, fmt.Errorf("douyin parser: task %s failed", taskID)
		case "canceled", "cancelled", "timeout", "expired":
			if taskError := mapValue(data, "error"); taskError != nil {
				if message := firstString(taskError, "message", "code"); message != "" {
					return nil, fmt.Errorf("douyin parser: task %s %s: %s", taskID, state, message)
				}
			}
			return nil, fmt.Errorf("douyin parser: task %s ended with state %s", taskID, state)
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("douyin parser: wait for task %s: %w", taskID, ctx.Err())
		case <-ticker.C:
		}
	}
}

// upstreamFailure reports errors embedded in HTTP 200 responses. Classic v4
// uses code 200 for success; the newer API uses a null error object.
func upstreamFailure(root map[string]any) error {
	if success, ok := root["success"].(bool); ok && !success {
		message := extractErrorMessage(root)
		if message == "" {
			message = "request failed"
		}
		return fmt.Errorf("douyin parser: %s", message)
	}
	if raw, ok := root["error"]; ok && raw != nil {
		switch typed := raw.(type) {
		case string:
			if strings.TrimSpace(typed) != "" {
				return fmt.Errorf("douyin parser: %s", strings.TrimSpace(typed))
			}
		case map[string]any:
			code := firstString(typed, "code")
			message := firstString(typed, "message", "msg", "detail", "reason")
			if code != "" || message != "" {
				return fmt.Errorf("douyin parser: %s %s", code, message)
			}
		}
	}
	if rawCode, ok := root["code"]; ok && rawCode != nil {
		code := numberValue(rawCode)
		if code >= 0 && code != 0 && code != 200 {
			message := extractErrorMessage(root)
			if message == "" {
				message = "upstream error"
			}
			return fmt.Errorf("douyin parser: code %v: %s", rawCode, message)
		}
	}
	if detail := mapValue(root, "detail"); detail != nil {
		message := firstString(detail, "message", "msg", "detail", "reason")
		if message != "" {
			return fmt.Errorf("douyin parser: %s", message)
		}
	}
	return nil
}
