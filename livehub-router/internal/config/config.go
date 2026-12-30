// Package config loads the router configuration from YAML and environment
// variables. Environment variables always win so the Docker image can be
// configured without baking secrets into an image layer.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

// Config is the root configuration document.
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Upstreams  UpstreamsConfig  `yaml:"upstreams"`
	MacOSAgent MacOSAgentConfig `yaml:"macos_agent"`
	Defaults   DefaultsConfig   `yaml:"defaults"`
}

// ServerConfig controls the public router listener.
type ServerConfig struct {
	Port                int    `yaml:"port"`
	AuthToken           string `yaml:"auth_token"`
	ReadTimeoutSeconds  int    `yaml:"read_timeout_seconds"`
	WriteTimeoutSeconds int    `yaml:"write_timeout_seconds"`
}

// UpstreamsConfig points at the platform parser services.
type UpstreamsConfig struct {
	XHSAPI       string `yaml:"xhs_api"`
	XHSPath      string `yaml:"xhs_path"`
	XHSCookie    string `yaml:"xhs_cookie"`
	DouyinAPI    string `yaml:"douyin_api"`
	DouyinPath   string `yaml:"douyin_path"`
	DouyinAPIKey string `yaml:"douyin_api_key"`
	// DouyinMinimal only affects the classic v4 hybrid endpoint. The dtk 5.x
	// endpoint ignores it.
	DouyinMinimal bool `yaml:"douyin_minimal"`
	// DouyinWaitSeconds is the long-poll window for dtk 5.x. If the task is
	// still running, the adapter polls /api/v1/tasks/{id} until the overall
	// upstream timeout.
	DouyinWaitSeconds int `yaml:"douyin_wait_seconds"`
	// DouyinIncludeRaw asks dtk 5.x for the untouched aweme payload, which is
	// what makes Douyin Live Photo motion URLs available.
	DouyinIncludeRaw bool `yaml:"douyin_include_raw"`
	TimeoutSeconds   int  `yaml:"timeout_seconds"`
}

// MacOSAgentConfig points at the livehub-macos service.
type MacOSAgentConfig struct {
	Endpoint       string `yaml:"endpoint"`
	AuthToken      string `yaml:"auth_token"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

// DefaultsConfig holds per-request defaults.
type DefaultsConfig struct {
	AlbumName       string `yaml:"album_name"`
	XHSAlbumName    string `yaml:"xhs_album_name"`
	DouyinAlbumName string `yaml:"douyin_album_name"`
	SaveToPhotos    bool   `yaml:"save_to_photos"`
}

// AlbumNameFor returns the platform-specific default album, falling back to
// the generic album_name (and then "LiveHub") when no platform value is set.
func (d DefaultsConfig) AlbumNameFor(platform string) string {
	var specific string
	switch platform {
	case model.PlatformXiaohongshu:
		specific = d.XHSAlbumName
	case model.PlatformDouyin:
		specific = d.DouyinAlbumName
	default:
		return fallbackAlbumName(d.AlbumName)
	}
	if trimmed := strings.TrimSpace(specific); trimmed != "" {
		return trimmed
	}
	return fallbackAlbumName(d.AlbumName)
}

func fallbackAlbumName(raw string) string {
	if trimmed := strings.TrimSpace(raw); trimmed != "" {
		return trimmed
	}
	return "LiveHub"
}

// Default returns a configuration that only needs secrets to be usable.
func Default() Config {
	return Config{
		Server: ServerConfig{
			Port:                8080,
			ReadTimeoutSeconds:  15,
			WriteTimeoutSeconds: 90,
		},
		Upstreams: UpstreamsConfig{
			XHSPath:           "/getXhsPicUrl",
			DouyinPath:        "/api/v1/douyin/video",
			DouyinMinimal:     false,
			DouyinWaitSeconds: 15,
			DouyinIncludeRaw:  true,
			TimeoutSeconds:    40,
		},
		MacOSAgent: MacOSAgentConfig{
			TimeoutSeconds: 30,
		},
		Defaults: DefaultsConfig{
			AlbumName:    "LiveHub",
			SaveToPhotos: true,
		},
	}
}

// Load reads an optional YAML file, applies LIVEHUB_* environment overrides
// and validates the result. An empty path skips the file (Docker style
// configuration).
func Load(path string) (*Config, error) {
	cfg := Default()

	if strings.TrimSpace(path) != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config %q: %w", path, err)
		}
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parse config %q: %w", path, err)
		}
	}

	if err := applyEnv(&cfg); err != nil {
		return nil, err
	}
	cfg.Upstreams.XHSAPI = normalizeHTTPURL(cfg.Upstreams.XHSAPI, "")
	cfg.Upstreams.DouyinAPI = normalizeHTTPURL(cfg.Upstreams.DouyinAPI, "")
	cfg.MacOSAgent.Endpoint = normalizeHTTPURL(cfg.MacOSAgent.Endpoint, "/api/v1/tasks")
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// normalizeHTTPURL makes first-run configuration forgiving: bare host:port
// values get an http:// scheme, and the macOS endpoint gets its default task
// path when the operator only entered host:port.
func normalizeHTTPURL(raw, defaultPath string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return trimmed
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "http://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return trimmed
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return trimmed
	}
	if defaultPath != "" {
		path := strings.TrimRight(parsed.Path, "/")
		if path == "" {
			path = defaultPath
		}
		parsed.Path = path
	}
	return parsed.String()
}

// Validate rejects configurations that would start an insecure or unusable
// router.
func (c *Config) Validate() error {
	var problems []error

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		problems = append(problems, fmt.Errorf("server.port must be between 1 and 65535, got %d", c.Server.Port))
	}
	if strings.TrimSpace(c.Server.AuthToken) == "" {
		problems = append(problems, errors.New("server.auth_token is required (set LIVEHUB_AUTH_TOKEN)"))
	}
	if c.Server.ReadTimeoutSeconds <= 0 {
		problems = append(problems, errors.New("server.read_timeout_seconds must be greater than 0"))
	}
	if c.Server.WriteTimeoutSeconds <= 0 {
		problems = append(problems, errors.New("server.write_timeout_seconds must be greater than 0"))
	}
	if err := validateHTTPURL("upstreams.xhs_api", c.Upstreams.XHSAPI); err != nil {
		problems = append(problems, err)
	}
	if err := validateHTTPURL("upstreams.douyin_api", c.Upstreams.DouyinAPI); err != nil {
		problems = append(problems, err)
	}
	if c.Upstreams.TimeoutSeconds <= 0 {
		problems = append(problems, errors.New("upstreams.timeout_seconds must be greater than 0"))
	}
	if c.Upstreams.DouyinWaitSeconds < 0 || c.Upstreams.DouyinWaitSeconds > 300 {
		problems = append(problems, errors.New("upstreams.douyin_wait_seconds must be between 0 and 300"))
	}
	if c.Upstreams.DouyinWaitSeconds > c.Upstreams.TimeoutSeconds {
		problems = append(problems, fmt.Errorf(
			"upstreams.douyin_wait_seconds (%d) must not exceed upstreams.timeout_seconds (%d)",
			c.Upstreams.DouyinWaitSeconds, c.Upstreams.TimeoutSeconds,
		))
	}
	if err := validateHTTPURL("macos_agent.endpoint", c.MacOSAgent.Endpoint); err != nil {
		problems = append(problems, err)
	}
	if strings.TrimSpace(c.MacOSAgent.AuthToken) == "" {
		problems = append(problems, errors.New("macos_agent.auth_token is required (set LIVEHUB_MACOS_TOKEN)"))
	}
	if c.MacOSAgent.TimeoutSeconds <= 0 {
		problems = append(problems, errors.New("macos_agent.timeout_seconds must be greater than 0"))
	}
	if strings.TrimSpace(c.Defaults.AlbumName) == "" {
		problems = append(problems, errors.New("defaults.album_name must not be empty"))
	}

	return errors.Join(problems...)
}

// UpstreamTimeout is the HTTP timeout for parser services.
func (c *Config) UpstreamTimeout() time.Duration {
	return time.Duration(c.Upstreams.TimeoutSeconds) * time.Second
}

// MacOSAgentTimeout is the HTTP timeout for pushing tasks to macOS.
func (c *Config) MacOSAgentTimeout() time.Duration {
	return time.Duration(c.MacOSAgent.TimeoutSeconds) * time.Second
}

// ReadTimeout is the HTTP server read timeout.
func (c *Config) ReadTimeout() time.Duration {
	return time.Duration(c.Server.ReadTimeoutSeconds) * time.Second
}

// WriteTimeout is the HTTP server write timeout.
func (c *Config) WriteTimeout() time.Duration {
	return time.Duration(c.Server.WriteTimeoutSeconds) * time.Second
}

func applyEnv(c *Config) error {
	setString := func(dst *string, name string) {
		if value, ok := os.LookupEnv(name); ok {
			*dst = value
		}
	}

	var errs []error
	setInt := func(dst *int, name string) {
		value, ok := os.LookupEnv(name)
		if !ok {
			return
		}
		parsed, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			return
		}
		*dst = parsed
	}

	setString(&c.Server.AuthToken, "LIVEHUB_AUTH_TOKEN")
	setString(&c.Upstreams.XHSAPI, "LIVEHUB_XHS_API")
	setString(&c.Upstreams.XHSPath, "LIVEHUB_XHS_PATH")
	setString(&c.Upstreams.XHSCookie, "LIVEHUB_XHS_COOKIE")
	setString(&c.Upstreams.DouyinAPI, "LIVEHUB_DOUYIN_API")
	setString(&c.Upstreams.DouyinPath, "LIVEHUB_DOUYIN_PATH")
	setString(&c.Upstreams.DouyinAPIKey, "LIVEHUB_DOUYIN_API_KEY")
	setString(&c.MacOSAgent.Endpoint, "LIVEHUB_MACOS_ENDPOINT")
	setString(&c.MacOSAgent.AuthToken, "LIVEHUB_MACOS_TOKEN")
	setString(&c.Defaults.AlbumName, "LIVEHUB_ALBUM_NAME")
	setString(&c.Defaults.XHSAlbumName, "LIVEHUB_XHS_ALBUM_NAME")
	setString(&c.Defaults.DouyinAlbumName, "LIVEHUB_DOUYIN_ALBUM_NAME")

	setInt(&c.Server.Port, "LIVEHUB_PORT")
	setInt(&c.Server.ReadTimeoutSeconds, "LIVEHUB_READ_TIMEOUT")
	setInt(&c.Server.WriteTimeoutSeconds, "LIVEHUB_WRITE_TIMEOUT")
	setInt(&c.Upstreams.TimeoutSeconds, "LIVEHUB_UPSTREAM_TIMEOUT")
	setInt(&c.MacOSAgent.TimeoutSeconds, "LIVEHUB_MACOS_TIMEOUT")

	if value, ok := os.LookupEnv("LIVEHUB_DOUYIN_MINIMAL"); ok {
		minimal, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			errs = append(errs, fmt.Errorf("LIVEHUB_DOUYIN_MINIMAL: %w", err))
		} else {
			c.Upstreams.DouyinMinimal = minimal
		}
	}
	if value, ok := os.LookupEnv("LIVEHUB_DOUYIN_INCLUDE_RAW"); ok {
		includeRaw, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			errs = append(errs, fmt.Errorf("LIVEHUB_DOUYIN_INCLUDE_RAW: %w", err))
		} else {
			c.Upstreams.DouyinIncludeRaw = includeRaw
		}
	}
	if value, ok := os.LookupEnv("LIVEHUB_DOUYIN_WAIT"); ok {
		wait, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			errs = append(errs, fmt.Errorf("LIVEHUB_DOUYIN_WAIT: %w", err))
		} else {
			c.Upstreams.DouyinWaitSeconds = wait
		}
	}
	if value, ok := os.LookupEnv("LIVEHUB_SAVE_TO_PHOTOS"); ok {
		save, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			errs = append(errs, fmt.Errorf("LIVEHUB_SAVE_TO_PHOTOS: %w", err))
		} else {
			c.Defaults.SaveToPhotos = save
		}
	}

	return errors.Join(errs...)
}

func validateHTTPURL(name, raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("%s is required", name)
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%s is not a valid URL: %w", name, err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%s must use http or https, got %q", name, parsed.Scheme)
	}
	if parsed.Host == "" {
		return fmt.Errorf("%s must include a host", name)
	}
	return nil
}
