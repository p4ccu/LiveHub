// Package parser turns a platform share link into a normalized list of media
// items that the macOS agent can download. Each upstream service gets its own
// adapter so new platforms only need a new Parser implementation.
package parser

import (
	"context"
	"errors"
	"net/url"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

// ErrNoMedia is returned when an upstream answered successfully but did not
// expose any downloadable image or video.
var ErrNoMedia = errors.New("no downloadable media found")

// ErrUnsupportedPlatform is returned when no adapter matches the link.
var ErrUnsupportedPlatform = errors.New("unsupported platform")

// Result is the platform-independent parsing result.
type Result struct {
	Platform string
	Title    string
	Author   string
	Items    []model.MediaItem
	Headers  map[string]string
}

// Parser is implemented by every upstream adapter.
type Parser interface {
	// Platform returns the value written to the task payload.
	Platform() string
	// Match reports whether the parser understands the given URL.
	Match(link *url.URL) bool
	// Parse resolves the share URL into downloadable media.
	Parse(ctx context.Context, shareURL string) (*Result, error)
}
