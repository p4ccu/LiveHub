package parser

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

func TestXHSParseLivePhotoGallery(t *testing.T) {
	var gotPath, gotMethod, gotCookie string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		gotCookie = payload["xhsCookie"]
		if payload["shareText"] != "https://xhslink.com/a/abc" {
			t.Errorf("shareText = %q", payload["shareText"])
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"picUrlArray": []string{
				"https://ci.xiaohongshu.com/note/image-1",
				"https://ci.xiaohongshu.com/note/image-2",
				"https://sns-video-qc.xhscdn.com/stream/motion-1.mp4",
				"https://sns-video-qc.xhscdn.com/stream/motion-2.mp4",
				"https://sns-video-qc.xhscdn.com/stream/note-video.mp4",
			},
		})
	}))
	defer server.Close()

	adapter, err := NewXHS(XHSOptions{
		BaseURL: server.URL,
		Path:    "/getXhsPicUrl",
		Cookie:  "a1=test-cookie",
		Client:  server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/getXhsPicUrl" {
		t.Errorf("request = %s %s", gotMethod, gotPath)
	}
	if gotCookie != "a1=test-cookie" {
		t.Errorf("cookie = %q", gotCookie)
	}
	if result.Platform != model.PlatformXiaohongshu {
		t.Errorf("platform = %q", result.Platform)
	}
	if len(result.Items) != 3 {
		t.Fatalf("items = %d, want 3: %#v", len(result.Items), result.Items)
	}
	for index := 0; index < 2; index++ {
		if result.Items[index].Type != model.MediaTypeLivePhoto {
			t.Errorf("item %d type = %q", index, result.Items[index].Type)
		}
	}
	if result.Items[2].Type != model.MediaTypeVideo {
		t.Errorf("last item type = %q", result.Items[2].Type)
	}
	if result.Headers["Referer"] != "https://www.xiaohongshu.com/" {
		t.Errorf("headers = %#v", result.Headers)
	}
}

func TestXHSLegacyPicUrlArrayUpgradesHTTPS(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"picUrlArray": []string{
				"http://ci.xiaohongshu.com/note/still.jpg",
				"http://sns-video-qc.xhscdn.com/stream/motion.mp4",
			},
		})
	}))
	defer server.Close()

	adapter, err := NewXHS(XHSOptions{BaseURL: server.URL, Client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Type != model.MediaTypeLivePhoto {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Items[0].ImageURL != "https://ci.xiaohongshu.com/note/still.jpg" {
		t.Errorf("image url = %q", result.Items[0].ImageURL)
	}
	if result.Items[0].VideoURL != "https://sns-video-qc.xhscdn.com/stream/motion.mp4" {
		t.Errorf("video url = %q", result.Items[0].VideoURL)
	}
}

func TestXHSParseStructuredItems(t *testing.T) {
	var gotImport string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotImport = r.URL.Query().Get("import")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"author": map[string]any{"nickname": "红书作者"},
			"picUrlArray": []string{
				"https://ci.xiaohongshu.com/live-still",
				"https://ci.xiaohongshu.com/static",
				"https://sns-video-hw.xhscdn.com/live.mov",
				"https://sns-video-hw.xhscdn.com/note-video.mp4",
			},
			"items": []map[string]any{
				{
					"index":             0,
					"type":              "image",
					"imageUrl":          "https://ci.xiaohongshu.com/live-still",
					"originalUrl":       "https://ci.xiaohongshu.com/live-still",
					"livePhotoVideoUrl": "https://sns-video-hw.xhscdn.com/live.mov",
					"isLivePhoto":       true,
				},
				{
					"index":       1,
					"type":        "image",
					"imageUrl":    "https://ci.xiaohongshu.com/static",
					"isLivePhoto": false,
				},
				{
					"index":        2,
					"type":         "image",
					"imageUrl":     "https://ci.xiaohongshu.com/cover",
					"isVideoCover": true,
					"isNoteCover":  true,
				},
				{
					"index":    3,
					"type":     "video",
					"videoUrl": "https://sns-video-hw.xhscdn.com/note-video.mp4",
				},
			},
		})
	}))
	defer server.Close()

	adapter, err := NewXHS(XHSOptions{BaseURL: server.URL, Path: "/getXhsPicUrl", Client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if gotImport != "0" {
		t.Errorf("import query = %q, want 0 to disable duplicate worker import", gotImport)
	}
	if result.Author != "红书作者" {
		t.Errorf("author = %q, want 红书作者", result.Author)
	}
	if len(result.Items) != 3 {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Items[0].Type != model.MediaTypeLivePhoto ||
		result.Items[0].VideoURL != "https://sns-video-hw.xhscdn.com/live.mov" {
		t.Errorf("live item = %#v", result.Items[0])
	}
	if result.Items[1].Type != model.MediaTypeImage {
		t.Errorf("static item = %#v", result.Items[1])
	}
	if result.Items[2].Type != model.MediaTypeVideo {
		t.Errorf("video item = %#v", result.Items[2])
	}
}

func TestXHSParseImagesOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"picUrlArray": []string{
				"https://ci.xiaohongshu.com/a",
				"https://ci.xiaohongshu.com/a", // duplicate is dropped
				"https://ci.xiaohongshu.com/b",
			},
		})
	}))
	defer server.Close()

	adapter, _ := NewXHS(XHSOptions{BaseURL: server.URL, Client: server.Client()})
	result, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc")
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

func TestXHSParseUpstreamError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "不包含图片"})
	}))
	defer server.Close()

	adapter, _ := NewXHS(XHSOptions{BaseURL: server.URL, Client: server.Client()})
	if _, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc"); err == nil {
		t.Fatal("Parse() should surface the upstream error")
	}
}

func TestXHSParseHTTPFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"boom"}`, http.StatusInternalServerError)
	}))
	defer server.Close()

	adapter, _ := NewXHS(XHSOptions{BaseURL: server.URL, Client: server.Client()})
	if _, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc"); err == nil {
		t.Fatal("Parse() should fail on HTTP 500")
	}
}

func TestXHSAuthorAliases(t *testing.T) {
	cases := []struct {
		name string
		body map[string]any
		want string
	}{
		{
			name: "root author string",
			body: map[string]any{"author": "作者A", "picUrlArray": []string{"https://ci.xiaohongshu.com/a.jpg"}},
			want: "作者A",
		},
		{
			name: "nested user nickname",
			body: map[string]any{
				"data":        map[string]any{"user": map[string]any{"nick_name": "作者B"}},
				"picUrlArray": []string{"https://ci.xiaohongshu.com/a.jpg"},
			},
			want: "作者B",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(test.body)
			}))
			defer server.Close()
			adapter, err := NewXHS(XHSOptions{BaseURL: server.URL, Client: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			result, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc")
			if err != nil {
				t.Fatal(err)
			}
			if result.Author != test.want {
				t.Errorf("author = %q, want %q", result.Author, test.want)
			}
		})
	}
}

type xhsRoutingClient struct {
	upstream *http.Client
	pageHTML string
}

func (c *xhsRoutingClient) Do(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodGet && req.URL.Hostname() == "xhslink.com" {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/html; charset=utf-8"}},
			Body:       io.NopCloser(strings.NewReader(c.pageHTML)),
			Request:    req,
		}, nil
	}
	return c.upstream.Do(req)
}

func TestXHSPageAuthorFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"picUrlArray": []string{"https://ci.xiaohongshu.com/a.jpg"},
			"items": []map[string]any{{
				"type":     "image",
				"imageUrl": "https://ci.xiaohongshu.com/a.jpg",
			}},
		})
	}))
	defer server.Close()

	html := `<script>window.__INITIAL_STATE__={"comments":[{"user":{"nickname":"评论者"}}],"noteData":{"desc":"笔记","user":{"userId":"1","nickName":"笔记作者"}}}</script>`
	adapter, err := NewXHS(XHSOptions{
		BaseURL:         server.URL,
		Client:          &xhsRoutingClient{upstream: server.Client(), pageHTML: html},
		FetchPageAuthor: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Parse(context.Background(), "https://xhslink.com/o/abc")
	if err != nil {
		t.Fatal(err)
	}
	if result.Author != "笔记作者" {
		t.Errorf("author = %q, want 笔记作者", result.Author)
	}
}

func TestParseXHSAuthorFromHTMLPrefersNoteAuthor(t *testing.T) {
	html := []byte(`{"comments":[{"user":{"nickname":"评论者"}}],"noteData":{"user":{"nickName":"\u7b14\u8bb0\u4f5c\u8005"}}}`)
	if got := parseXHSAuthorFromHTML(html); got != "笔记作者" {
		t.Errorf("author = %q, want 笔记作者", got)
	}
}

func TestXHSParseNoMedia(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"picUrlArray": []string{}})
	}))
	defer server.Close()

	adapter, _ := NewXHS(XHSOptions{BaseURL: server.URL, Client: server.Client()})
	if _, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc"); !errors.Is(err, ErrNoMedia) {
		t.Fatalf("error = %v, want ErrNoMedia", err)
	}
}

func TestXHSBaseURLAlreadyContainsPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewEncoder(w).Encode(map[string]any{"picUrlArray": []string{"https://ci.xiaohongshu.com/a"}})
	}))
	defer server.Close()

	adapter, err := NewXHS(XHSOptions{
		BaseURL: server.URL + "/getXhsPicUrl",
		Path:    "/getXhsPicUrl",
		Client:  server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.Parse(context.Background(), "https://xhslink.com/a/abc"); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/getXhsPicUrl" {
		t.Errorf("path = %q, want a single /getXhsPicUrl", gotPath)
	}
}
