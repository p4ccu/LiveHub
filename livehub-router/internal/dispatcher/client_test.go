package dispatcher

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

func TestDispatchSendsTaskWithBearerToken(t *testing.T) {
	var received model.TaskRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer mac-secret" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode task: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"accepted"}`))
	}))
	defer server.Close()

	client := New(server.URL+"/api/v1/tasks", "mac-secret", 5*time.Second)
	task := model.TaskRequest{
		TaskID:       "lh_20261126_9f8a7b",
		Platform:     model.PlatformXiaohongshu,
		Title:        "作品标题",
		AlbumName:    "LiveHub",
		SaveToPhotos: true,
		Headers:      map[string]string{"Referer": "https://www.xiaohongshu.com/"},
		Items: []model.MediaItem{
			{Type: model.MediaTypeLivePhoto, ImageURL: "https://img/1.jpg", VideoURL: "https://vid/1.mp4"},
		},
	}
	if err := client.Dispatch(context.Background(), task); err != nil {
		t.Fatalf("Dispatch() error = %v", err)
	}
	if received.TaskID != task.TaskID || received.Platform != task.Platform {
		t.Errorf("received = %#v", received)
	}
	if len(received.Items) != 1 || received.Items[0].Type != model.MediaTypeLivePhoto {
		t.Errorf("items = %#v", received.Items)
	}
}

func TestDispatchRejectsErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":true,"reason":"invalid token"}`))
	}))
	defer server.Close()

	client := New(server.URL+"/api/v1/tasks", "wrong", 5*time.Second)
	err := client.Dispatch(context.Background(), model.TaskRequest{TaskID: "lh_test"})
	if err == nil {
		t.Fatal("Dispatch() should fail on HTTP 401")
	}
	if !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "invalid token") {
		t.Errorf("error = %q", err)
	}
}

func TestDispatchHonorsContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	client := New(server.URL, "token", time.Second)
	if err := client.Dispatch(ctx, model.TaskRequest{TaskID: "lh_test"}); err == nil {
		t.Fatal("Dispatch() should fail when the context expires")
	}
}
