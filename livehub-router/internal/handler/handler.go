// Package handler exposes the HTTP API of livehub-router.
package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/p4ccu/LiveHub/livehub-router/internal/config"
	"github.com/p4ccu/LiveHub/livehub-router/internal/middleware"
	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
	"github.com/p4ccu/LiveHub/livehub-router/internal/parser"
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

	api := engine.Group("/api/v1")
	api.Use(middleware.Auth(cfg.Server.AuthToken))
	api.POST("/dispatch", handler.dispatch)

	return engine
}

func (h *Handler) dispatch(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxDispatchBody)

	var request DispatchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			h.fail(c, http.StatusRequestEntityTooLarge, "请求体过大")
			return
		}
		h.fail(c, http.StatusBadRequest, "请求体不是有效的 JSON")
		return
	}

	rawText := strings.TrimSpace(request.RawText)
	if rawText == "" {
		h.fail(c, http.StatusBadRequest, "raw_text 不能为空")
		return
	}

	shareURL, selected, err := parser.ResolveShareURL(rawText, h.parsers)
	if err != nil {
		if errors.Is(err, parser.ErrUnsupportedPlatform) {
			h.fail(c, http.StatusBadRequest, "暂不支持该平台链接")
		} else {
			h.fail(c, http.StatusBadRequest, err.Error())
		}
		return
	}

	parseCtx, cancelParse := context.WithTimeout(c.Request.Context(), h.cfg.UpstreamTimeout())
	defer cancelParse()

	result, err := selected.Parse(parseCtx, shareURL)
	if err != nil {
		h.logger.Error("upstream parse failed",
			"platform", selected.Platform(),
			"url", shareURL,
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
		albumName = h.cfg.Defaults.AlbumName
	}
	saveToPhotos := h.cfg.Defaults.SaveToPhotos
	if request.SaveToPhotos != nil {
		saveToPhotos = *request.SaveToPhotos
	}

	task := model.TaskRequest{
		TaskID:       model.NewTaskID(time.Now()),
		Platform:     selected.Platform(),
		Title:        result.Title,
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
