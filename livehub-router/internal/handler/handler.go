// Package handler exposes the HTTP API of livehub-router.
package handler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/p4ccu/LiveHub/livehub-router/internal/config"
	"github.com/p4ccu/LiveHub/livehub-router/internal/middleware"
	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
	"github.com/p4ccu/LiveHub/livehub-router/internal/parser"
	"github.com/p4ccu/LiveHub/livehub-router/internal/webassets"
)

const maxDispatchBody = 64 << 10

// TaskDispatcher abstracts dispatcher.Client so handlers can be tested with a
// fake macOS agent.
type TaskDispatcher interface {
	Dispatch(ctx context.Context, task model.TaskRequest) error
}

// Handler serves /api/v1/dispatch.
type Handler struct {
	cfg        *config.Config
	parsers    []parser.Parser
	dispatcher TaskDispatcher
	logger     *slog.Logger
}

// DispatchRequest is the iOS Shortcuts request body.
type DispatchRequest struct {
	RawText      string `json:"raw_text"`
	AlbumName    string `json:"album_name"`
	SaveToPhotos *bool  `json:"save_to_photos"`
}

// NewRouter wires middleware and routes.
func NewRouter(cfg *config.Config, parsers []parser.Parser, dispatcher TaskDispatcher, logger *slog.Logger) *gin.Engine {
	if logger == nil {
		logger = slog.Default()
	}
	handler := &Handler{
		cfg:        cfg,
		parsers:    parsers,
		dispatcher: dispatcher,
		logger:     logger,
	}

	engine := gin.New()
	_ = engine.SetTrustedProxies(nil)
	engine.Use(gin.Logger(), gin.Recovery())
	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	engine.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(brandLandingHTML))
	})
	engine.GET("/logo.svg", func(c *gin.Context) {
		serveBrandAsset(c, "image/svg+xml", webassets.LogoSVG)
	})
	engine.GET("/favicon.svg", func(c *gin.Context) {
		serveBrandAsset(c, "image/svg+xml", webassets.LogoSVG)
	})
	engine.GET("/logo.png", func(c *gin.Context) {
		serveBrandAsset(c, "image/png", webassets.LogoPNG)
	})
	engine.GET("/favicon.ico", func(c *gin.Context) {
		serveBrandAsset(c, "image/x-icon", webassets.FaviconICO)
	})

	api := engine.Group("/api/v1")
	api.Use(middleware.Auth(cfg.Server.AuthToken, logger))
	api.POST("/dispatch", handler.dispatch)

	return engine
}

func (h *Handler) dispatch(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxDispatchBody)
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			h.logger.Warn("dispatch request rejected",
				"reason", "request_body_too_large",
				"client_ip", c.ClientIP(),
				"method", c.Request.Method,
				"path", c.Request.URL.RequestURI(),
				"error", err,
			)
			h.fail(c, http.StatusRequestEntityTooLarge, "请求体过大")
			return
		}
		h.logger.Warn("dispatch request rejected",
			"reason", "read_request_body_failed",
			"client_ip", c.ClientIP(),
			"method", c.Request.Method,
			"path", c.Request.URL.RequestURI(),
			"error", err,
		)
		h.fail(c, http.StatusBadRequest, "读取请求体失败")
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(rawBody))
	bodyPreview, bodyTruncated := previewBytes(rawBody, 2048)

	h.logger.Info("dispatch request received",
		"client_ip", c.ClientIP(),
		"method", c.Request.Method,
		"path", c.Request.URL.RequestURI(),
		"host", c.Request.Host,
		"user_agent", c.GetHeader("User-Agent"),
		"content_type", c.GetHeader("Content-Type"),
		"body_bytes", len(rawBody),
		"body_truncated", bodyTruncated,
		"body", bodyPreview,
	)

	var request DispatchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			h.logger.Warn("dispatch request rejected",
				"reason", "request_body_too_large",
				"client_ip", c.ClientIP(),
				"error", err,
			)
			h.fail(c, http.StatusRequestEntityTooLarge, "请求体过大")
			return
		}
		h.logger.Warn("dispatch request rejected",
			"reason", "invalid_json",
			"client_ip", c.ClientIP(),
			"content_type", c.GetHeader("Content-Type"),
			"error", err,
			"body_truncated", bodyTruncated,
			"body", bodyPreview,
		)
		h.fail(c, http.StatusBadRequest, "请求体不是有效的 JSON")
		return
	}

	h.logger.Info("dispatch request parsed",
		"client_ip", c.ClientIP(),
		"raw_text", truncateRunes(strings.TrimSpace(request.RawText), 1000),
		"album_name", request.AlbumName,
		"save_to_photos_set", request.SaveToPhotos != nil,
		"save_to_photos", request.SaveToPhotos,
	)

	rawText := strings.TrimSpace(request.RawText)
	if rawText == "" {
		h.logger.Warn("dispatch request rejected",
			"reason", "empty_raw_text",
			"client_ip", c.ClientIP(),
			"raw_text", request.RawText,
			"album_name", request.AlbumName,
		)
		h.fail(c, http.StatusBadRequest, "raw_text 不能为空")
		return
	}

	shareURL, selected, err := parser.ResolveShareURL(rawText, h.parsers)
	if err != nil {
		h.logger.Warn("dispatch request rejected",
			"reason", "resolve_share_url_failed",
			"client_ip", c.ClientIP(),
			"raw_text", truncateRunes(rawText, 1000),
			"error", err,
		)
		if errors.Is(err, parser.ErrUnsupportedPlatform) {
			h.fail(c, http.StatusBadRequest, "暂不支持该平台链接")
		} else {
			h.fail(c, http.StatusBadRequest, err.Error())
		}
		return
	}
	h.logger.Info("dispatch share url resolved",
		"platform", selected.Platform(),
		"share_url", shareURL,
		"raw_text", truncateRunes(rawText, 1000),
	)

	parseCtx, cancelParse := context.WithTimeout(c.Request.Context(), h.cfg.UpstreamTimeout())
	defer cancelParse()

	result, err := selected.Parse(parseCtx, shareURL)
	if err != nil {
		h.logger.Error("upstream parse failed",
			"platform", selected.Platform(),
			"url", shareURL,
			"client_ip", c.ClientIP(),
			"error", err,
		)
		message := "上游解析失败"
		if errors.Is(err, parser.ErrNoMedia) {
			message = "上游未返回可下载的媒体"
		}
		h.fail(c, http.StatusBadGateway, message)
		return
	}
	if result == nil || len(result.Items) == 0 {
		h.fail(c, http.StatusBadGateway, "上游未返回可下载的媒体")
		return
	}

	albumName := strings.TrimSpace(request.AlbumName)
	if albumName == "" {
		albumName = h.cfg.Defaults.AlbumNameFor(selected.Platform())
	}
	saveToPhotos := h.cfg.Defaults.SaveToPhotos
	if request.SaveToPhotos != nil {
		saveToPhotos = *request.SaveToPhotos
	}

	h.logger.Info("dispatch media parsed",
		"platform", selected.Platform(),
		"title", result.Title,
		"author", result.Author,
		"items", len(result.Items),
		"album_name", albumName,
		"save_to_photos", saveToPhotos,
		"headers", len(result.Headers),
	)

	task := model.TaskRequest{
		TaskID:       model.NewTaskID(time.Now()),
		Platform:     selected.Platform(),
		Title:        result.Title,
		Author:       strings.TrimSpace(result.Author),
		AlbumName:    albumName,
		SaveToPhotos: saveToPhotos,
		Headers:      result.Headers,
		Items:        result.Items,
	}

	dispatchCtx, cancelDispatch := context.WithTimeout(c.Request.Context(), h.cfg.MacOSAgentTimeout())
	defer cancelDispatch()

	if err := h.dispatcher.Dispatch(dispatchCtx, task); err != nil {
		h.logger.Error("dispatch to macOS failed",
			"task_id", task.TaskID,
			"platform", task.Platform,
			"error", err,
		)
		h.fail(c, http.StatusBadGateway, "任务分发至 macOS 失败")
		return
	}

	h.logger.Info("task dispatched",
		"task_id", task.TaskID,
		"platform", task.Platform,
		"items", len(task.Items),
		"save_to_photos", task.SaveToPhotos,
	)

	c.JSON(http.StatusOK, model.Response{
		Code:     0,
		Message:  "任务已分发至 macOS",
		Platform: task.Platform,
		TaskID:   task.TaskID,
	})
}

func (h *Handler) fail(c *gin.Context, status int, message string) {
	c.JSON(status, model.Response{
		Code:    status,
		Message: message,
	})
}

func previewBytes(data []byte, limit int) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	if len(data) <= limit {
		return string(data), false
	}
	return string(data[:limit]), true
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "..."
}

func serveBrandAsset(c *gin.Context, contentType string, data []byte) {
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, contentType, data)
}

const brandLandingHTML = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>LiveHub</title>
<link rel="icon" href="favicon.ico">
<link rel="icon" type="image/svg+xml" href="favicon.svg">
<style>
  :root { color-scheme: light dark; }
  * { box-sizing: border-box; }
  body {
    margin: 0; min-height: 100vh; display: grid; place-items: center;
    font-family: -apple-system, BlinkMacSystemFont, "SF Pro Display", "Segoe UI", sans-serif;
    background: radial-gradient(circle at 20% 10%, #5ce1ff55, transparent 45%),
                radial-gradient(circle at 85% 90%, #a855f755, transparent 45%), #0b1020;
  }
  main {
    width: min(92vw, 520px); padding: 42px 36px; text-align: center; color: #fff;
    border-radius: 32px; border: 1px solid #ffffff30;
    background: linear-gradient(145deg, #ffffff26, #ffffff0a);
    box-shadow: 0 30px 80px #0008; backdrop-filter: blur(24px) saturate(1.4);
  }
  img { width: 128px; height: 128px; border-radius: 30px; box-shadow: 0 18px 40px #0006; }
  h1 { margin: 20px 0 6px; font-size: 34px; letter-spacing: -0.03em; }
  p { margin: 0 0 24px; color: #ffffffb8; }
  a {
    display: inline-block; margin: 6px; padding: 11px 20px; color: #fff; text-decoration: none;
    border-radius: 999px; border: 1px solid #ffffff36; background: #ffffff1c;
  }
</style>
</head>
<body>
<main>
  <img src="logo.svg" alt="LiveHub">
  <h1>LiveHub</h1>
  <p>面向 iOS 快捷指令的跨平台无水印媒体路由与实况照片中枢</p>
  <a href="healthz">健康检查</a>
  <a href="logo.png">Logo PNG</a>
</main>
</body>
</html>
`
