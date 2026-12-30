package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("LIVEHUB_AUTH_TOKEN", "router-secret")
	t.Setenv("LIVEHUB_XHS_API", "http://xhs-parser:7776/getXhsPicUrl")
	t.Setenv("LIVEHUB_DOUYIN_API", "http://douyin-parser:80/api/v1/douyin/video")
	t.Setenv("LIVEHUB_MACOS_ENDPOINT", "http://mac-agent:9090/api/v1/tasks")
	t.Setenv("LIVEHUB_MACOS_TOKEN", "mac-secret")
}

func TestLoadEnvironmentOnly(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("LIVEHUB_PORT", "18080")
	t.Setenv("LIVEHUB_ALBUM_NAME", "EnvAlbum")
	t.Setenv("LIVEHUB_SAVE_TO_PHOTOS", "false")
	t.Setenv("LIVEHUB_DOUYIN_MINIMAL", "false")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.Port != 18080 {
		t.Errorf("port = %d, want 18080", cfg.Server.Port)
	}
	if cfg.Server.AuthToken != "router-secret" {
		t.Errorf("auth token = %q", cfg.Server.AuthToken)
	}
	if cfg.Defaults.AlbumName != "EnvAlbum" {
		t.Errorf("album = %q", cfg.Defaults.AlbumName)
	}
	if cfg.Defaults.SaveToPhotos {
		t.Error("save_to_photos should be false")
	}
	if cfg.Upstreams.DouyinMinimal {
		t.Error("douyin_minimal should be false")
	}
	if cfg.Upstreams.XHSAPI != "http://xhs-parser:7776/getXhsPicUrl" {
		t.Errorf("xhs api = %q", cfg.Upstreams.XHSAPI)
	}
	if cfg.Upstreams.DouyinAPI != "http://douyin-parser:80/api/v1/douyin/video" {
		t.Errorf("douyin api = %q", cfg.Upstreams.DouyinAPI)
	}
	if cfg.MacOSAgentTimeout().Seconds() != 30 {
		t.Errorf("mac timeout = %v", cfg.MacOSAgentTimeout())
	}
}

func TestLoadRejectsBareHostURLsWithClearError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("LIVEHUB_XHS_API", "192.168.0.145:7776")

	_, err := Load("")
	if err == nil {
		t.Fatal("Load() should reject bare host:port without scheme")
	}
	if !strings.Contains(err.Error(), "http://") {
		t.Fatalf("error should tell the user to add http://, got: %v", err)
	}
}

func TestValidateRejectsUpstreamEndpointWithoutPath(t *testing.T) {
	cfg := Default()
	cfg.Server.AuthToken = "router-secret"
	cfg.Upstreams.XHSAPI = "http://xhs-parser:7776"
	cfg.Upstreams.DouyinAPI = "http://douyin-parser:80"
	cfg.MacOSAgent.Endpoint = "http://mac-agent:9090/api/v1/tasks"
	cfg.MacOSAgent.AuthToken = "mac-secret"

	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "full endpoint path") {
		t.Fatalf("Validate() error = %v, want full endpoint path errors", err)
	}
	if !strings.Contains(err.Error(), "/getXhsPicUrl") || !strings.Contains(err.Error(), "/api/v1/douyin/video") {
		t.Fatalf("Validate() error = %v, want both endpoint examples", err)
	}
}

func TestValidateRejectsMacOSEndpointWithoutTaskPath(t *testing.T) {
	cfg := Default()
	cfg.Server.AuthToken = "router-secret"
	cfg.Upstreams.XHSAPI = "http://xhs-parser:7776/getXhsPicUrl"
	cfg.Upstreams.DouyinAPI = "http://douyin-parser:80/api/v1/douyin/video"
	cfg.MacOSAgent.Endpoint = "http://mac-agent:9090"
	cfg.MacOSAgent.AuthToken = "mac-secret"

	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "/api/v1/tasks") {
		t.Fatalf("Validate() error = %v, want missing /api/v1/tasks path error", err)
	}
}

func TestPlatformAlbumDefaults(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("LIVEHUB_ALBUM_NAME", "FallbackAlbum")
	t.Setenv("LIVEHUB_XHS_ALBUM_NAME", "小红书相簿")
	t.Setenv("LIVEHUB_DOUYIN_ALBUM_NAME", "抖音相簿")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Defaults.AlbumNameFor(model.PlatformXiaohongshu) != "小红书相簿" {
		t.Errorf("xhs album = %q", cfg.Defaults.AlbumNameFor(model.PlatformXiaohongshu))
	}
	if cfg.Defaults.AlbumNameFor(model.PlatformDouyin) != "抖音相簿" {
		t.Errorf("douyin album = %q", cfg.Defaults.AlbumNameFor(model.PlatformDouyin))
	}
	if cfg.Defaults.AlbumNameFor("other") != "FallbackAlbum" {
		t.Errorf("fallback album = %q", cfg.Defaults.AlbumNameFor("other"))
	}

	fallback := DefaultsConfig{AlbumName: "FallbackAlbum"}
	if fallback.AlbumNameFor(model.PlatformXiaohongshu) != "FallbackAlbum" {
		t.Error("empty platform album should fall back to album_name")
	}
}

func TestLoadEnvironmentTimeoutOverrides(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("LIVEHUB_READ_TIMEOUT", "21")
	t.Setenv("LIVEHUB_WRITE_TIMEOUT", "75")
	t.Setenv("LIVEHUB_UPSTREAM_TIMEOUT", "55")
	t.Setenv("LIVEHUB_MACOS_TIMEOUT", "19")
	t.Setenv("LIVEHUB_DOUYIN_WAIT", "0")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Server.ReadTimeoutSeconds != 21 || cfg.Server.WriteTimeoutSeconds != 75 {
		t.Errorf("server timeouts = %d/%d", cfg.Server.ReadTimeoutSeconds, cfg.Server.WriteTimeoutSeconds)
	}
	if cfg.Upstreams.TimeoutSeconds != 55 {
		t.Errorf("upstream timeout = %d, want 55", cfg.Upstreams.TimeoutSeconds)
	}
	if cfg.MacOSAgent.TimeoutSeconds != 19 {
		t.Errorf("mac timeout = %d, want 19", cfg.MacOSAgent.TimeoutSeconds)
	}
	if cfg.Upstreams.DouyinWaitSeconds != 0 {
		t.Errorf("douyin wait = %d, want explicit 0", cfg.Upstreams.DouyinWaitSeconds)
	}
}

func TestValidateRejectsDouyinWaitLongerThanUpstreamTimeout(t *testing.T) {
	cfg := Default()
	cfg.Server.AuthToken = "router-secret"
	cfg.Upstreams.XHSAPI = "http://xhs-parser:7776/getXhsPicUrl"
	cfg.Upstreams.DouyinAPI = "http://douyin-parser:80/api/v1/douyin/video"
	cfg.MacOSAgent.Endpoint = "http://mac-agent:9090/api/v1/tasks"
	cfg.MacOSAgent.AuthToken = "mac-secret"
	cfg.Upstreams.TimeoutSeconds = 10
	cfg.Upstreams.DouyinWaitSeconds = 11

	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "douyin_wait_seconds") {
		t.Fatalf("Validate() error = %v, want douyin wait consistency error", err)
	}
}

func TestLoadYAMLAndEnvironmentOverride(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("LIVEHUB_PORT", "19090")
	// Only the secrets come from the environment in this test so the YAML
	// upstream values can be asserted.
	_ = os.Unsetenv("LIVEHUB_XHS_API")
	_ = os.Unsetenv("LIVEHUB_DOUYIN_API")
	_ = os.Unsetenv("LIVEHUB_MACOS_ENDPOINT")

	path := filepath.Join(t.TempDir(), "config.yaml")
	content := `
server:
  port: 8080
  auth_token: "from-file"
  read_timeout_seconds: 11
  write_timeout_seconds: 12
upstreams:
  xhs_api: "http://file-xhs:7776/getXhsPicUrl"
  douyin_api: "http://file-douyin:80/api/v1/douyin/video"
  douyin_minimal: false
  douyin_wait_seconds: 5
  timeout_seconds: 7
macos_agent:
  endpoint: "http://file-mac:9090/api/v1/tasks"
  auth_token: "file-mac-token"
  timeout_seconds: 9
defaults:
  album_name: "FileAlbum"
  save_to_photos: false
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.Port != 19090 {
		t.Errorf("port = %d, env should win", cfg.Server.Port)
	}
	if cfg.Server.AuthToken != "router-secret" {
		t.Errorf("token = %q, env should win", cfg.Server.AuthToken)
	}
	if cfg.Server.ReadTimeoutSeconds != 11 || cfg.Server.WriteTimeoutSeconds != 12 {
		t.Errorf("server timeouts = %d/%d", cfg.Server.ReadTimeoutSeconds, cfg.Server.WriteTimeoutSeconds)
	}
	if cfg.Upstreams.XHSAPI != "http://file-xhs:7776/getXhsPicUrl" {
		t.Errorf("xhs api = %q", cfg.Upstreams.XHSAPI)
	}
	if cfg.Upstreams.DouyinAPI != "http://file-douyin:80/api/v1/douyin/video" {
		t.Errorf("douyin api = %q", cfg.Upstreams.DouyinAPI)
	}
	if cfg.Upstreams.DouyinMinimal {
		t.Error("douyin_minimal from file should be false")
	}
	if cfg.Defaults.AlbumName != "FileAlbum" {
		t.Errorf("album = %q", cfg.Defaults.AlbumName)
	}
}

func TestValidateRejectsMissingSecrets(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() should reject missing tokens and endpoints")
	} else {
		for _, fragment := range []string{"auth_token", "xhs_api", "douyin_api", "macos_agent"} {
			if !strings.Contains(err.Error(), fragment) {
				t.Errorf("error %q does not mention %q", err.Error(), fragment)
			}
		}
	}
}

func TestLoadRejectsInvalidEnvironmentValue(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("LIVEHUB_PORT", "not-a-number")

	if _, err := Load(""); err == nil {
		t.Fatal("Load() should reject an invalid LIVEHUB_PORT")
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Fatal("Load() should reject a missing explicit config file")
	}
}

func TestExampleConfigIsValid(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "config.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := Default()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("config.example.yaml is not valid YAML: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("config.example.yaml does not validate: %v", err)
	}
	if cfg.Upstreams.XHSAPI != "http://CHANGE_ME_NAS_IP:7776/getXhsPicUrl" {
		t.Errorf("example xhs api = %q", cfg.Upstreams.XHSAPI)
	}
	if cfg.Upstreams.DouyinAPI != "http://CHANGE_ME_NAS_IP:10088/api/v1/douyin/video" {
		t.Errorf("example douyin api = %q", cfg.Upstreams.DouyinAPI)
	}
	if !cfg.Upstreams.DouyinIncludeRaw || cfg.Upstreams.DouyinWaitSeconds != 15 {
		t.Errorf("example douyin options = %+v", cfg.Upstreams)
	}
	if cfg.Defaults.AlbumName != "LiveHub" {
		t.Errorf("example album = %q", cfg.Defaults.AlbumName)
	}
}
