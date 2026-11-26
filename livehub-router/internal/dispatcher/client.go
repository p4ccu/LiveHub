// Package dispatcher pushes normalized tasks to the livehub-macos agent.
package dispatcher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

const maxAgentResponse = 64 << 10

// Client is an authenticated HTTP client for POST /api/v1/tasks.
type Client struct {
	endpoint string
	token    string
	http     *http.Client
}

// New builds a dispatcher client. The endpoint must already include the task
// path, matching the README contract.
func New(endpoint, token string, timeout time.Duration) *Client {
	return &Client{
		endpoint: endpoint,
		token:    token,
		http: &http.Client{
			Timeout: timeout,
		},
	}
}

// Dispatch sends the task and treats any non-2xx response as a failure.
func (c *Client) Dispatch(ctx context.Context, task model.TaskRequest) error {
	body, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("encode task: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build task request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "livehub-router/1.0")

	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("call macOS agent: %w", err)
	}
	defer response.Body.Close()

	responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, maxAgentResponse))
	if readErr != nil {
		return fmt.Errorf("read macOS agent response: %w", readErr)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		detail := strings.TrimSpace(string(responseBody))
		if len(detail) > 300 {
			detail = detail[:300]
		}
		if detail == "" {
			detail = http.StatusText(response.StatusCode)
		}
		return fmt.Errorf("macOS agent returned %s: %s", response.Status, detail)
	}
	return nil
}
