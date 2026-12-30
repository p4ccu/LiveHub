package parser

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

func newDouyinServer(t *testing.T, body string, check func(*http.Request)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if check != nil {
			check(r)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
}

func TestDouyinMinimalVideo(t *testing.T) {
	server := newDouyinServer(t, `{
		"code": 200,
		"router": "/api/hybrid/video_data",
		"data": {
			"type": "video",
			"platform": "douyin",
			"desc": "视频标题",
			"video_data": {
				"wm_video_url": "https://aweme.snssdk.com/aweme/v1/playwm/?video_id=low",
				"nwm_video_url": "https://aweme.snssdk.com/aweme/v1/play/?video_id=ok",
				"nwm_video_url_HQ": "https://v26.douyin.com/highest.mp4"
			}
		}
	}`, func(r *http.Request) {
		if r.URL.Query().Get("url") != "https://v.douyin.com/abc/" {
			t.Errorf("url query = %q", r.URL.Query().Get("url"))
		}
		if r.URL.Query().Get("minimal") != "true" {
			t.Errorf("minimal query = %q", r.URL.Query().Get("minimal"))
		}
	})
	defer server.Close()

	adapter, err := NewDouyin(DouyinOptions{BaseURL: server.URL, Minimal: true, Client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if result.Title != "视频标题" {
		t.Errorf("title = %q", result.Title)
	}
	if len(result.Items) != 1 || result.Items[0].Type != model.MediaTypeVideo {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Items[0].VideoURL != "https://v26.douyin.com/highest.mp4" {
		t.Errorf("video url = %q", result.Items[0].VideoURL)
	}
}

func TestDouyinMinimalImages(t *testing.T) {
	server := newDouyinServer(t, `{
		"code": 200,
		"data": {
			"type": "image",
			"desc": "图集",
			"image_data": {
				"no_watermark_image_list": ["https://p1.douyinpic.com/1.jpg", "https://p1.douyinpic.com/2.jpg"],
				"watermark_image_list": ["https://watermark/1.jpg"]
			}
		}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Minimal: true, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(result.Items))
	}
	for _, item := range result.Items {
		if item.Type != model.MediaTypeImage {
			t.Errorf("type = %q", item.Type)
		}
	}
}

func TestDouyinRawLivePhoto(t *testing.T) {
	server := newDouyinServer(t, `{
		"code": 200,
		"data": {
			"aweme_detail": {
				"desc": "实况作品",
				"author": {"nickname": "抖音作者"},
				"images": [
					{
						"url_list": ["https://p3.douyinpic.com/image-1.jpg"],
						"video": {"play_addr": {"url_list": ["https://v3.douyinpic.com/motion-1.mp4"]}}
					},
					{"url_list": ["https://p3.douyinpic.com/image-2.jpg"]}
				],
				"video": {"play_addr": {"url_list": ["https://v26.douyin.com/note-video.mp4"]}}
			}
		}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Minimal: false, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Author != "抖音作者" {
		t.Errorf("author = %q, want 抖音作者", result.Author)
	}
	if result.Items[0].Type != model.MediaTypeLivePhoto {
		t.Errorf("item 0 type = %q", result.Items[0].Type)
	}
	if result.Items[0].VideoURL != "https://v3.douyinpic.com/motion-1.mp4" {
		t.Errorf("live video = %q", result.Items[0].VideoURL)
	}
	if result.Items[1].Type != model.MediaTypeImage {
		t.Errorf("item 1 type = %q", result.Items[1].Type)
	}
	if result.Title != "实况作品" {
		t.Errorf("title = %q", result.Title)
	}
}

func TestDouyinChoosesHighestBitrate(t *testing.T) {
	server := newDouyinServer(t, `{
		"data": {
			"aweme_detail": {
				"desc": "bitrate",
				"video": {
					"bit_rate": [
						{"bit_rate": 1000, "play_addr": {"url_list": ["https://low.example/low.mp4"]}},
						{"bit_rate": 3000, "play_addr": {"url_list": ["https://high.example/high.mp4"]}}
					]
				}
			}
		}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://www.douyin.com/video/123")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 || result.Items[0].VideoURL != "https://high.example/high.mp4" {
		t.Fatalf("items = %#v", result.Items)
	}
}

func TestDouyinNormalizedDownloads(t *testing.T) {
	server := newDouyinServer(t, `{
		"data": {
			"title": "新版接口",
			"downloads": {
				"images": ["https://img.example/1.jpg", "https://img.example/2.jpg"],
				"video": "https://video.example/out.mp4"
			}
		}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://www.douyin.com/video/123")
	if err != nil {
		t.Fatal(err)
	}
	if result.Title != "新版接口" {
		t.Errorf("title = %q", result.Title)
	}
	if len(result.Items) != 3 {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Items[2].Type != model.MediaTypeVideo {
		t.Errorf("last type = %q", result.Items[2].Type)
	}
}

func TestDouyinAPIKeyHeader(t *testing.T) {
	server := newDouyinServer(t, `{"data":{"downloads":{"video":"https://video.example/out.mp4"}}}`, func(r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer dtk_test" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("X-API-Key") != "dtk_test" {
			t.Errorf("X-API-Key = %q", r.Header.Get("X-API-Key"))
		}
	})
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, APIKey: "dtk_test", Client: server.Client()})
	if _, err := adapter.Parse(context.Background(), "https://www.douyin.com/video/123"); err != nil {
		t.Fatal(err)
	}
}

func TestDouyinEmbeddedError(t *testing.T) {
	server := newDouyinServer(t, `{"error":{"code":"INVALID_PARAM","message":"bad link"}}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	_, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err == nil || !strings.Contains(err.Error(), "bad link") {
		t.Fatalf("error = %v", err)
	}
}

func TestDouyinLegacyErrorCode(t *testing.T) {
	server := newDouyinServer(t, `{"code":400,"message":"parse failed"}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	if _, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/"); err == nil {
		t.Fatal("Parse() should fail")
	}
}

func TestDouyinNoMedia(t *testing.T) {
	server := newDouyinServer(t, `{"code":200,"data":{"type":"image"}}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	if _, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/"); !errors.Is(err, ErrNoMedia) {
		t.Fatalf("error = %v, want ErrNoMedia", err)
	}
}

func TestDouyinDtkNormalizedVideo(t *testing.T) {
	server := newDouyinServer(t, `{
		"success": true,
		"data": {
			"platform": "douyin",
			"content_id": "123",
			"kind": "video",
			"title": "新版标题",
			"description": "描述",
			"media": {
				"video": {"url": "https://video.example/main.mp4", "urls": [], "watermark": false},
				"streams": [
					{"url": "https://video.example/720.mp4", "bitrate": 1000, "watermark": false},
					{"url": "https://video.example/1080.mp4", "bitrate": 3000, "watermark": false},
					{"url": "https://video.example/wm.mp4", "bitrate": 9999, "watermark": true}
				],
				"images": []
			},
			"raw": null
		},
		"error": null,
		"meta": {"request_id": "test"}
	}`, func(r *http.Request) {
		if r.URL.Query().Get("include_raw") != "true" {
			t.Errorf("include_raw = %q", r.URL.Query().Get("include_raw"))
		}
		if r.URL.Query().Get("wait") != "15" {
			t.Errorf("wait = %q", r.URL.Query().Get("wait"))
		}
	})
	defer server.Close()

	adapter, err := NewDouyin(DouyinOptions{
		BaseURL:     server.URL,
		WaitSeconds: 15,
		IncludeRaw:  true,
		Client:      server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if result.Title != "新版标题" {
		t.Errorf("title = %q", result.Title)
	}
	if len(result.Items) != 1 || result.Items[0].Type != model.MediaTypeVideo {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Items[0].VideoURL != "https://video.example/1080.mp4" {
		t.Errorf("video = %q, want highest non-watermark stream", result.Items[0].VideoURL)
	}
}

func TestDouyinDtkNormalizedImages(t *testing.T) {
	server := newDouyinServer(t, `{
		"success": true,
		"data": {
			"title": "图集标题",
			"kind": "image_album",
			"media": {
				"video": null,
				"streams": [],
				"images": [
					{"url": "https://img.example/1.jpg", "urls": [], "width": 1080, "height": 1440},
					{"url": "https://img.example/2.jpg", "urls": [], "width": 1080, "height": 1440}
				]
			}
		},
		"error": null,
		"meta": {}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("items = %#v", result.Items)
	}
	for _, item := range result.Items {
		if item.Type != model.MediaTypeImage {
			t.Errorf("type = %q", item.Type)
		}
	}
}

func TestDouyinDtkLivePhotoFromRaw(t *testing.T) {
	server := newDouyinServer(t, `{
		"success": true,
		"data": {
			"title": "实况",
			"kind": "image_album",
			"media": {"images": [{"url": "https://img.example/still.jpg"}]},
			"raw": {
				"images": [
					{
						"url_list": ["https://img.example/still.jpg"],
						"video": {"play_addr": {"url_list": ["https://video.example/motion.mp4"]}}
					}
				]
			}
		},
		"error": null,
		"meta": {}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, IncludeRaw: true, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 || result.Items[0].Type != model.MediaTypeLivePhoto {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Items[0].VideoURL != "https://video.example/motion.mp4" {
		t.Errorf("motion = %q", result.Items[0].VideoURL)
	}
}

func TestDouyinDtkAcceptedThenPolled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/douyin/video":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{
				"success": true,
				"data": {"task_id": "task-1", "state": "running"},
				"error": null,
				"meta": {}
			}`))
		case "/api/v1/tasks/task-1":
			_, _ = w.Write([]byte(`{
				"success": true,
				"data": {
					"task_id": "task-1",
					"state": "done",
					"data": {
						"title": "轮询结果",
						"kind": "video",
						"media": {
							"video": {"url": "https://video.example/polled.mp4", "watermark": false},
							"streams": [],
							"images": []
						}
					}
				},
				"error": null,
				"meta": {}
			}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, WaitSeconds: 1, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if result.Title != "轮询结果" {
		t.Errorf("title = %q", result.Title)
	}
	if len(result.Items) != 1 || result.Items[0].VideoURL != "https://video.example/polled.mp4" {
		t.Fatalf("items = %#v", result.Items)
	}
}

func TestDouyinDtkFailureEnvelope(t *testing.T) {
	server := newDouyinServer(t, `{
		"success": false,
		"data": null,
		"error": {"code": "INVALID_PARAM", "message": "bad link"},
		"meta": {}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	_, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err == nil || !strings.Contains(err.Error(), "bad link") {
		t.Fatalf("error = %v", err)
	}
}

func TestDouyinDtkImageAlbumIgnoresEmbeddedVideo(t *testing.T) {
	server := newDouyinServer(t, `{
		"success": true,
		"data": {
			"title": "图集",
			"kind": "image_album",
			"media": {
				"video": {"url": "https://video.example/bgm.mp4", "watermark": false},
				"streams": [
					{"url": "https://video.example/slide.mp4", "bitrate": 3000, "watermark": false}
				],
				"images": [
					{"url": "https://img.example/1.jpg"},
					{"url": "https://img.example/2.jpg"}
				]
			},
			"nwm_video_url_HQ": "https://video.example/payload.mp4"
		},
		"error": null,
		"meta": {}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("items = %#v, want only 2 images", result.Items)
	}
	for _, item := range result.Items {
		if item.Type != model.MediaTypeImage {
			t.Errorf("item type = %q, want image", item.Type)
		}
	}
}

func TestDouyinDtkLivePhotoIgnoresEmbeddedMediaVideo(t *testing.T) {
	server := newDouyinServer(t, `{
		"success": true,
		"data": {
			"title": "实况",
			"kind": "image_album",
			"media": {
				"video": {"url": "https://video.example/bgm.mp4", "watermark": false},
				"streams": [
					{"url": "https://video.example/slide.mp4", "bitrate": 3000, "watermark": false}
				],
				"images": [{"url": "https://img.example/still.jpg"}]
			},
			"raw": {
				"images": [
					{
						"url_list": ["https://img.example/still.jpg"],
						"video": {"play_addr": {"url_list": ["https://video.example/motion.mp4"]}}
					}
				]
			}
		},
		"error": null,
		"meta": {}
	}`, nil)
	defer server.Close()

	adapter, _ := NewDouyin(DouyinOptions{BaseURL: server.URL, IncludeRaw: true, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Type != model.MediaTypeLivePhoto {
		t.Fatalf("items = %#v, want only one live photo", result.Items)
	}
	if result.Items[0].VideoURL != "https://video.example/motion.mp4" {
		t.Errorf("motion = %q", result.Items[0].VideoURL)
	}
}

func TestDouyinWaitSecondsExplicitZeroVsUnset(t *testing.T) {
	tests := []struct {
		name         string
		waitSeconds  int
		waitSet      bool
		expectedWait string
	}{
		{name: "explicit zero", waitSeconds: 0, waitSet: true, expectedWait: "0"},
		{name: "unset defaults to 10", waitSeconds: 0, waitSet: false, expectedWait: "10"},
		{name: "explicit fifteen", waitSeconds: 15, waitSet: false, expectedWait: "15"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var gotWait string
			server := newDouyinServer(t, `{"data":{"video_data":{"wm_video_url":"https://video.example/out.mp4"}}}`, func(r *http.Request) {
				gotWait = r.URL.Query().Get("wait")
			})
			defer server.Close()

			adapter, err := NewDouyin(DouyinOptions{
				BaseURL:        server.URL,
				WaitSeconds:    test.waitSeconds,
				WaitSecondsSet: test.waitSet,
				Client:         server.Client(),
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/"); err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if gotWait != test.expectedWait {
				t.Errorf("wait query = %q, want %q", gotWait, test.expectedWait)
			}
		})
	}
}

func TestDouyinDtkPollingTerminalStates(t *testing.T) {
	for _, terminalState := range []string{"canceled", "cancelled", "timeout", "expired"} {
		t.Run(terminalState, func(t *testing.T) {
			polls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/v1/douyin/video":
					w.WriteHeader(http.StatusAccepted)
					_, _ = w.Write([]byte(`{"success":true,"data":{"task_id":"task-terminal","state":"running"},"error":null}`))
				case "/api/v1/tasks/task-terminal":
					polls++
					_, _ = w.Write([]byte(`{"success":true,"data":{"task_id":"task-terminal","state":"` + terminalState + `"},"error":null}`))
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()

			adapter, err := NewDouyin(DouyinOptions{
				BaseURL:        server.URL,
				WaitSeconds:    1,
				WaitSecondsSet: true,
				Client:         server.Client(),
			})
			if err != nil {
				t.Fatal(err)
			}
			_, err = adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
			if err == nil || !strings.Contains(err.Error(), terminalState) {
				t.Fatalf("error = %v, want terminal state %q", err, terminalState)
			}
			if polls != 1 {
				t.Errorf("polls = %d, want 1 (terminal state must stop immediately)", polls)
			}
		})
	}
}

func TestDouyinNormalizedAuthorObject(t *testing.T) {
	server := newDouyinServer(t, `{
		"success": true,
		"data": {
			"desc": "归一化作者",
			"author": {"nickname": "抖音归一化作者"},
			"downloads": {"video": "https://video.example/out.mp4"}
		}
	}`, nil)
	defer server.Close()

	adapter, err := NewDouyin(DouyinOptions{BaseURL: server.URL, Client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/")
	if err != nil {
		t.Fatal(err)
	}
	if result.Author != "抖音归一化作者" {
		t.Errorf("author = %q, want 抖音归一化作者", result.Author)
	}
}

func TestDouyinFullEndpointURLKeepsItsPath(t *testing.T) {
	var gotPath string
	server := newDouyinServer(t, `{"data":{"downloads":{"video":"https://video.example/out.mp4"}}}`, func(r *http.Request) {
		gotPath = r.URL.Path
	})
	defer server.Close()

	adapter, err := NewDouyin(DouyinOptions{
		BaseURL: server.URL + "/custom/endpoint",
		APIKey:  "dtk_test",
		Client:  server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.Parse(context.Background(), "https://v.douyin.com/abc/"); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if gotPath != "/custom/endpoint" {
		t.Fatalf("request path = %q, want /custom/endpoint", gotPath)
	}
}
