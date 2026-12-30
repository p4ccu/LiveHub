// Package model contains the JSON contracts shared by the router, the
// upstream parsers and the macOS agent. Keep the field names in sync with the
// Codable models in livehub-macos/Sources/LiveHubMac/Models/TaskModels.swift.
package model

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// Supported platforms.
const (
	PlatformXiaohongshu = "xiaohongshu"
	PlatformDouyin      = "douyin"
)

// MediaType is the discriminator used by the macOS downloader.
type MediaType string

const (
	MediaTypeLivePhoto MediaType = "live_photo"
	MediaTypeImage     MediaType = "image"
	MediaTypeVideo     MediaType = "video"
)

// MediaItem describes one downloadable unit. A live photo owns both an image
// and a video URL; image/video items only own their respective URL.
type MediaItem struct {
	Type     MediaType `json:"type"`
	ImageURL string    `json:"image_url,omitempty"`
	VideoURL string    `json:"video_url,omitempty"`
}

// TaskRequest is the payload sent to POST /api/v1/tasks on the macOS agent.
type TaskRequest struct {
	TaskID       string            `json:"task_id"`
	Platform     string            `json:"platform"`
	Title        string            `json:"title,omitempty"`
	Author       string            `json:"author,omitempty"`
	AlbumName    string            `json:"album_name"`
	SaveToPhotos bool              `json:"save_to_photos"`
	Headers      map[string]string `json:"headers,omitempty"`
	Items        []MediaItem       `json:"items"`
}

// Response is the envelope returned by every router endpoint.
type Response struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	Platform string `json:"platform,omitempty"`
	TaskID   string `json:"task_id,omitempty"`
}

// NewTaskID returns an identifier in the form lh_20261126_9f8a7b.
func NewTaskID(now time.Time) string {
	var raw [3]byte
	if _, err := rand.Read(raw[:]); err != nil {
		// crypto/rand should never fail on supported platforms; fall back to
		// nanoseconds so a task is never created without an ID.
		return fmt.Sprintf("lh_%s_%06x", now.Format("20060102"), now.UnixNano()&0xffffff)
	}
	return fmt.Sprintf("lh_%s_%s", now.Format("20060102"), hex.EncodeToString(raw[:]))
}
