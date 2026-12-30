package model

import (
	"encoding/json"
	"regexp"
	"testing"
	"time"
)

func TestTaskRequestJSONContract(t *testing.T) {
	task := TaskRequest{
		TaskID:       "lh_20261126_9f8a7b",
		Platform:     PlatformXiaohongshu,
		Title:        "作品标题",
		Author:       "作者昵称",
		AlbumName:    "LiveHub",
		SaveToPhotos: true,
		Headers:      map[string]string{"Referer": "https://www.xiaohongshu.com/"},
		Items: []MediaItem{
			{Type: MediaTypeLivePhoto, ImageURL: "https://img/1.jpg", VideoURL: "https://vid/1.mp4"},
			{Type: MediaTypeImage, ImageURL: "https://img/2.jpg"},
			{Type: MediaTypeVideo, VideoURL: "https://vid/3.mp4"},
		},
	}

	data, err := json.Marshal(task)
	if err != nil {
		t.Fatal(err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{"task_id", "platform", "title", "author", "album_name", "save_to_photos", "headers", "items"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("missing top-level field %q in %s", key, data)
		}
	}

	items, ok := decoded["items"].([]any)
	if !ok || len(items) != 3 {
		t.Fatalf("items = %#v", decoded["items"])
	}
	first := items[0].(map[string]any)
	for _, key := range []string{"type", "image_url", "video_url"} {
		if _, ok := first[key]; !ok {
			t.Errorf("missing item field %q in %#v", key, first)
		}
	}
	if first["type"] != "live_photo" {
		t.Errorf("type = %v", first["type"])
	}

	// Empty values must be omitted so the Swift optional URLs stay nil.
	if _, exists := first["image_url"].(string); !exists {
		t.Error("image_url should be present for a live photo")
	}
	second := items[1].(map[string]any)
	if _, exists := second["video_url"]; exists {
		t.Errorf("image item must omit video_url: %#v", second)
	}
}

func TestNewTaskIDFormat(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.Local)
	id := NewTaskID(now)

	if !regexp.MustCompile(`^lh_20261126_[0-9a-f]{6}$`).MatchString(id) {
		t.Fatalf("NewTaskID() = %q", id)
	}
	if again := NewTaskID(now); again == id {
		t.Fatalf("two task IDs collided: %q", id)
	}
}
