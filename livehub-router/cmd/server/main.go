// Command server starts the LiveHub routing gateway.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/gin-gonic/gin"

	"github.com/p4ccu/LiveHub/livehub-router/internal/config"
	"github.com/p4ccu/LiveHub/livehub-router/internal/dispatcher"
	"github.com/p4ccu/LiveHub/livehub-router/internal/handler"
	"github.com/p4ccu/LiveHub/livehub-router/internal/parser"
)

// version is injected by the release build:
// -ldflags "-X main.version=<X.Y.Z>".
var version = "dev"

func main() {
	if err := run(); err != nil {
		slog.Default().Error("livehub-router stopped", "version", version, "error", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String(
		"config",
		os.Getenv("LIVEHUB_CONFIG"),
		"path to a YAML config file (optional; LIVEHUB_* environment variables are always applied)",
	)
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	if os.Getenv(gin.EnvGinMode) == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	upstreamClient := &http.Client{Timeout: cfg.UpstreamTimeout()}

	xhsParser, err := parser.NewXHS(parser.XHSOptions{
		BaseURL: cfg.Upstreams.XHSAPI,
		Path:    cfg.Upstreams.XHSPath,
		Cookie:  cfg.Upstreams.XHSCookie,
		Client:  upstreamClient,
	})
	if err != nil {
		return fmt.Errorf("configure xhs parser: %w", err)
	}

	douyinWaitSeconds := cfg.Upstreams.DouyinWaitSeconds
	douyinParser, err := parser.NewDouyin(parser.DouyinOptions{
		BaseURL:        cfg.Upstreams.DouyinAPI,
		Path:           cfg.Upstreams.DouyinPath,
		APIKey:         cfg.Upstreams.DouyinAPIKey,
		Minimal:        cfg.Upstreams.DouyinMinimal,
		WaitSeconds:    douyinWaitSeconds,
		WaitSecondsSet: true,
		IncludeRaw:     cfg.Upstreams.DouyinIncludeRaw,
		Client:         upstreamClient,
	})
	if err != nil {
		return fmt.Errorf("configure douyin parser: %w", err)
	}

	agent := dispatcher.New(cfg.MacOSAgent.Endpoint, cfg.MacOSAgent.AuthToken, cfg.MacOSAgentTimeout())

	engine := handler.NewRouter(
		cfg,
		[]parser.Parser{xhsParser, douyinParser},
		agent,
		logger,
	)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout(),
		WriteTimeout:      cfg.WriteTimeout(),
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("livehub-router listening", "addr", server.Addr, "version", version)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
			return
		}
		serverErrors <- nil
	}()

	select {
	case err := <-serverErrors:
		return err
	case <-ctx.Done():
		logger.Info("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		return <-serverErrors
	}
}
