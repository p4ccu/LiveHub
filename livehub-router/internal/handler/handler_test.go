package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/p4ccu/LiveHub/livehub-router/internal/config"
	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
	"github.com/p4ccu/LiveHub/livehub-router/internal/parser"
)

type fakeParser struct {
	platform string
	host     string
	result   *parser.Result
	err      error
	gotURL   string
}

func (f *fakeParser) Platform() string { return f.platform }

func (f *fakeParser) Match(link *url.URL) bool {
	return strings.HasSuffix(strings.ToLower(link.Hostname()), f.host)
}

func (f *fakeParser) Parse(ctx context.Context, shareURL string) (*parser.Result, error) {
	f.gotURL = shareURL
	return f.result, f.err
}

type fakeDispatcher struct {
	task  model.TaskRequest
	err   error
	calls int
}

func (d *fakeDispatcher) Dispatch(ctx context.Context, task model.TaskRequest) error {
	d.calls++
	d.task = task
	return d.err
}

func testConfig() *config.Config {
	cfg := config.Default()
	cfg.Server.AuthToken = "router-secret"
	cfg.Upstreams.XHSAPI = "http://xhs-parser:7776/getXhsPicUrl"
	cfg.Upstreams.DouyinAPI = "http://douyin-parser:80/api/v1/douyin/video"
	cfg.MacOSAgent.Endpoint = "http://mac-agent:9090/api/v1/tasks"
	cfg.MacOSAgent.AuthToken = "mac-secret"
	return &cfg
}

func testRouter(t *testing.T, p parser.Parser, d TaskDispatcher) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	parsers := []parser.Parser{}
	if p != nil {
		parsers = append(parsers, p)
	}
	return NewRouter(testConfig(), parsers, d, nil)
}

func doDispatch(engine http.Handler, token, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/dispatch", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)
	return recorder
}

func TestDispatchRequiresAuthentication(t *testing.T) {
	engine := testRouter(t, nil, &fakeDispatcher{})
	recorder := doDispatch(engine, "", `{"raw_text":"https://xhslink.com/a/abc"}`)
	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", recorder.Code)
	}
}

func TestDispatchLogsRequestDetailsForInvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	engine := NewRouter(testConfig(), nil, &fakeDispatcher{}, logger)

	recorder := doDispatch(engine, "router-secret", `{"raw_text":`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
	logs := buf.String()
	for _, want := range []string{
		"dispatch request received",
		"dispatch request rejected",
		"reason=invalid_json",
		`body="{\"raw_text\":`,
	} {
		if !strings.Contains(logs, want) {
			t.Errorf("log does not contain %q:\n%s", want, logs)
		}
	}
	if strings.Contains(logs, "router-secret") {
		t.Errorf("log must not contain raw router token:\n%s", logs)
	}
}

func TestDispatchRejectsInvalidBodies(t *testing.T) {
	engine := testRouter(t, nil, &fakeDispatcher{})

	recorder := doDispatch(engine, "router-secret", "{not-json")
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("invalid json status = %d", recorder.Code)
	}

	recorder = doDispatch(engine, "router-secret", `{"raw_text":"   "}`)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("empty raw_text status = %d", recorder.Code)
	}

	recorder = doDispatch(engine, "router-secret", `{"raw_text":"没有链接"}`)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("missing link status = %d", recorder.Code)
	}
}

func TestDispatchRejectsUnsupportedPlatform(t *testing.T) {
	fake := &fakeParser{platform: "xiaohongshu", host: "xhslink.com"}
	engine := testRouter(t, fake, &fakeDispatcher{})
	recorder := doDispatch(engine, "router-secret", `{"raw_text":"https://example.com/video/1"}`)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", recorder.Code)
	}
}

func TestDispatchUsesPlatformSpecificAlbumDefaults(t *testing.T) {
	cfg := testConfig()
	cfg.Defaults.AlbumName = "FallbackAlbum"
	cfg.Defaults.XHSAlbumName = "小红书相簿"
	cfg.Defaults.DouyinAlbumName = "抖音相簿"

	xhsFake := &fakeParser{
		platform: model.PlatformXiaohongshu,
		host:     "xhslink.com",
		result: &parser.Result{
			Platform: model.PlatformXiaohongshu,
			Items:    []model.MediaItem{{Type: model.MediaTypeImage, ImageURL: "https://img/1.jpg"}},
		},
	}
	xhsAgent := &fakeDispatcher{}
	engine := NewRouter(cfg, []parser.Parser{xhsFake}, xhsAgent, nil)
	if recorder := doDispatch(engine, "router-secret", `{"raw_text":"https://xhslink.com/a/abc"}`); recorder.Code != http.StatusOK {
		t.Fatalf("xhs dispatch status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if xhsAgent.task.AlbumName != "小红书相簿" {
		t.Errorf("xhs album = %q, want 小红书相簿", xhsAgent.task.AlbumName)
	}

	douyinFake := &fakeParser{
		platform: model.PlatformDouyin,
		host:     "douyin.com",
		result: &parser.Result{
			Platform: model.PlatformDouyin,
			Items:    []model.MediaItem{{Type: model.MediaTypeVideo, VideoURL: "https://vid/1.mp4"}},
		},
	}
	douyinAgent := &fakeDispatcher{}
	engine = NewRouter(cfg, []parser.Parser{douyinFake}, douyinAgent, nil)
	if recorder := doDispatch(engine, "router-secret", `{"raw_text":"https://v.douyin.com/abc/"}`); recorder.Code != http.StatusOK {
		t.Fatalf("douyin dispatch status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if douyinAgent.task.AlbumName != "抖音相簿" {
		t.Errorf("douyin album = %q, want 抖音相簿", douyinAgent.task.AlbumName)
	}

	overrideAgent := &fakeDispatcher{}
	engine = NewRouter(cfg, []parser.Parser{xhsFake}, overrideAgent, nil)
	if recorder := doDispatch(engine, "router-secret",
		`{"raw_text":"https://xhslink.com/a/abc","album_name":"手动相簿"}`); recorder.Code != http.StatusOK {
		t.Fatalf("override dispatch status = %d", recorder.Code)
	}
	if overrideAgent.task.AlbumName != "手动相簿" {
		t.Errorf("explicit album = %q, want 手动相簿", overrideAgent.task.AlbumName)
	}
}

func TestDispatchPicksFirstSupportedLinkFromMultipleURLs(t *testing.T) {
	fake := &fakeParser{
		platform: model.PlatformXiaohongshu,
		host:     "xhslink.com",
		result: &parser.Result{
			Platform: model.PlatformXiaohongshu,
			Items:    []model.MediaItem{{Type: model.MediaTypeImage, ImageURL: "https://img/1.jpg"}},
		},
	}
	engine := testRouter(t, fake, &fakeDispatcher{})
	recorder := doDispatch(engine, "router-secret",
		`{"raw_text":"先看 https://example.com/video/1 再看 https://xhslink.com/a/abc"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if fake.gotURL != "https://xhslink.com/a/abc" {
		t.Errorf("parser got %q, want first supported link", fake.gotURL)
	}
}

func TestDispatchSuccessUsesDefaults(t *testing.T) {
	fake := &fakeParser{
		platform: model.PlatformXiaohongshu,
		host:     "xhslink.com",
		result: &parser.Result{
			Platform: model.PlatformXiaohongshu,
			Title:    "",
			Author:   "作者昵称",
			Items: []model.MediaItem{
				{Type: model.MediaTypeLivePhoto, ImageURL: "https://img/1.jpg", VideoURL: "https://vid/1.mp4"},
			},
			Headers: map[string]string{"Referer": "https://www.xiaohongshu.com/"},
		},
	}
	agent := &fakeDispatcher{}
	engine := testRouter(t, fake, agent)

	recorder := doDispatch(engine, "router-secret", `{"raw_text":"看看这个 https://xhslink.com/a/abc ，好用"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var response model.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Code != 0 || response.Message != "任务已分发至 macOS" {
		t.Errorf("response = %#v", response)
	}
	if response.Platform != model.PlatformXiaohongshu {
		t.Errorf("platform = %q", response.Platform)
	}
	if !regexp.MustCompile(`^lh_\d{8}_[0-9a-f]{6}$`).MatchString(response.TaskID) {
		t.Errorf("task id = %q", response.TaskID)
	}

	if fake.gotURL != "https://xhslink.com/a/abc" {
		t.Errorf("parser got %q", fake.gotURL)
	}
	if agent.calls != 1 {
		t.Fatalf("dispatcher calls = %d", agent.calls)
	}
	if agent.task.TaskID != response.TaskID {
		t.Errorf("task id mismatch: %q vs %q", agent.task.TaskID, response.TaskID)
	}
	if agent.task.AlbumName != "LiveHub" || !agent.task.SaveToPhotos {
		t.Errorf("defaults not applied: %#v", agent.task)
	}
	if agent.task.Author != "作者昵称" {
		t.Errorf("author = %q, want 作者昵称", agent.task.Author)
	}
	if agent.task.Headers["Referer"] != "https://www.xiaohongshu.com/" {
		t.Errorf("headers = %#v", agent.task.Headers)
	}
	if len(agent.task.Items) != 1 || agent.task.Items[0].Type != model.MediaTypeLivePhoto {
		t.Errorf("items = %#v", agent.task.Items)
	}
}

func TestDispatchOverridesAlbumAndSaveToPhotos(t *testing.T) {
	fake := &fakeParser{
		platform: model.PlatformDouyin,
		host:     "douyin.com",
		result: &parser.Result{
			Platform: model.PlatformDouyin,
			Title:    "作品标题",
			Items: []model.MediaItem{
				{Type: model.MediaTypeVideo, VideoURL: "https://vid/1.mp4"},
			},
		},
	}
	agent := &fakeDispatcher{}
	engine := testRouter(t, fake, agent)

	recorder := doDispatch(engine, "router-secret",
		`{"raw_text":"https://v.douyin.com/abc/","album_name":"  旅行  ","save_to_photos":false}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if agent.task.AlbumName != "旅行" {
		t.Errorf("album = %q", agent.task.AlbumName)
	}
	if agent.task.SaveToPhotos {
		t.Error("save_to_photos should be overridden to false")
	}
	if agent.task.Title != "作品标题" {
		t.Errorf("title = %q", agent.task.Title)
	}
}

func TestDispatchParseFailure(t *testing.T) {
	fake := &fakeParser{platform: model.PlatformXiaohongshu, host: "xhslink.com", err: errors.New("upstream down")}
	engine := testRouter(t, fake, &fakeDispatcher{})

	recorder := doDispatch(engine, "router-secret", `{"raw_text":"https://xhslink.com/a/abc"}`)
	if recorder.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", recorder.Code)
	}
}

func TestDispatchNoMedia(t *testing.T) {
	fake := &fakeParser{
		platform: model.PlatformXiaohongshu,
		host:     "xhslink.com",
		result:   &parser.Result{Platform: model.PlatformXiaohongshu},
	}
	engine := testRouter(t, fake, &fakeDispatcher{})

	recorder := doDispatch(engine, "router-secret", `{"raw_text":"https://xhslink.com/a/abc"}`)
	if recorder.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", recorder.Code)
	}
}

func TestDispatchAgentFailure(t *testing.T) {
	fake := &fakeParser{
		platform: model.PlatformXiaohongshu,
		host:     "xhslink.com",
		result: &parser.Result{
			Platform: model.PlatformXiaohongshu,
			Items:    []model.MediaItem{{Type: model.MediaTypeImage, ImageURL: "https://img/1.jpg"}},
		},
	}
	agent := &fakeDispatcher{err: errors.New("agent unreachable")}
	engine := testRouter(t, fake, agent)

	recorder := doDispatch(engine, "router-secret", `{"raw_text":"https://xhslink.com/a/abc"}`)
	if recorder.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", recorder.Code)
	}
}

func TestHealthEndpointIsPublic(t *testing.T) {
	engine := testRouter(t, nil, &fakeDispatcher{})
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d", recorder.Code)
	}
}

func TestBrandAssetsAndLandingPage(t *testing.T) {
	engine := testRouter(t, nil, &fakeDispatcher{})
	cases := []struct {
		path        string
		contentType string
		prefix      string
	}{
		{"/logo.svg", "image/svg+xml", "<?xml"},
		{"/favicon.svg", "image/svg+xml", "<?xml"},
		{"/logo.png", "image/png", "\x89PNG"},
		{"/favicon.ico", "image/x-icon", ""},
	}
	for _, test := range cases {
		request := httptest.NewRequest(http.MethodGet, test.path, nil)
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Errorf("%s status = %d", test.path, recorder.Code)
			continue
		}
		if got := recorder.Header().Get("Content-Type"); got != test.contentType {
			t.Errorf("%s content-type = %q, want %q", test.path, got, test.contentType)
		}
		if test.prefix != "" && !strings.HasPrefix(recorder.Body.String(), test.prefix) {
			t.Errorf("%s body prefix mismatch", test.path)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("landing status = %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "logo.svg") || !strings.Contains(recorder.Body.String(), "LiveHub") {
		t.Errorf("landing page missing brand content")
	}
}
