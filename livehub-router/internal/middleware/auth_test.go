package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(Auth("correct-token"))
	engine.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	tests := []struct {
		name          string
		authorization string
		wantStatus    int
	}{
		{name: "valid token", authorization: "Bearer correct-token", wantStatus: http.StatusOK},
		{name: "lowercase scheme", authorization: "bearer correct-token", wantStatus: http.StatusOK},
		{name: "missing header", authorization: "", wantStatus: http.StatusUnauthorized},
		{name: "wrong token", authorization: "Bearer wrong-token", wantStatus: http.StatusUnauthorized},
		{name: "wrong scheme", authorization: "Basic correct-token", wantStatus: http.StatusUnauthorized},
		{name: "empty token", authorization: "Bearer ", wantStatus: http.StatusUnauthorized},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if test.authorization != "" {
				request.Header.Set("Authorization", test.authorization)
			}
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if test.wantStatus == http.StatusUnauthorized && recorder.Header().Get("WWW-Authenticate") == "" {
				t.Error("missing WWW-Authenticate header")
			}
		})
	}
}

func TestAuthLogsSanitizedFailureDetailsWithoutRawTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	engine := gin.New()
	engine.Use(Auth("expected-secret-token", logger))
	engine.POST("/api/v1/dispatch", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/dispatch",
		strings.NewReader(`{"raw_text":"https://xhslink.com/a/abc","album_name":"测试"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer wrong-secret-token")
	request.Header.Set("User-Agent", "Shortcuts/1.0")
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", recorder.Code)
	}
	logs := buf.String()
	for _, want := range []string{
		"unauthorized request",
		"reason=token_mismatch",
		"authorization_present=true",
		"authorization_scheme=Bearer",
		"provided_token_length=18",
		"expected_token_length=21",
		"User-Agent",
		`body="{\"raw_text\":\"https://xhslink.com/a/abc\",\"album_name\":\"测试\"}"`,
	} {
		if !strings.Contains(logs, want) {
			t.Errorf("log does not contain %q:\n%s", want, logs)
		}
	}
	for _, secret := range []string{"wrong-secret-token", "expected-secret-token"} {
		if strings.Contains(logs, secret) {
			t.Errorf("log must not contain raw token %q:\n%s", secret, logs)
		}
	}
}

func TestAuthLogsMissingHeaderAndRawTokenRedaction(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	engine := gin.New()
	engine.Use(Auth("expected-secret-token", logger))
	engine.POST("/api/v1/dispatch", func(c *gin.Context) { c.Status(http.StatusOK) })

	missing := httptest.NewRequest(http.MethodPost, "/api/v1/dispatch", strings.NewReader(`{"raw_text":"x"}`))
	missing.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, missing)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("missing header status = %d, want 401", recorder.Code)
	}
	if logs := buf.String(); !strings.Contains(logs, "reason=missing_authorization_header") || !strings.Contains(logs, `body="{\"raw_text\":\"x\"}"`) {
		t.Errorf("missing header log missing details:\n%s", logs)
	}

	buf.Reset()
	rawToken := "super-secret-token-without-bearer"
	badScheme := httptest.NewRequest(http.MethodPost, "/api/v1/dispatch", strings.NewReader(`{}`))
	badScheme.Header.Set("Authorization", rawToken)
	recorder = httptest.NewRecorder()
	engine.ServeHTTP(recorder, badScheme)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("bad scheme status = %d, want 401", recorder.Code)
	}
	logs := buf.String()
	if !strings.Contains(logs, "reason=unsupported_authorization_scheme") || !strings.Contains(logs, "authorization_scheme=<redacted>") {
		t.Errorf("bad scheme log missing redacted details:\n%s", logs)
	}
	if strings.Contains(logs, rawToken) {
		t.Errorf("log must not contain raw token:\n%s", logs)
	}
}

func TestAuthMiddlewareRejectsEverythingWhenTokenIsEmpty(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(Auth(""))
	engine.GET("/protected", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.Header.Set("Authorization", "Bearer anything")
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", recorder.Code)
	}
}
