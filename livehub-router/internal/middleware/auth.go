// Package middleware contains the router's HTTP middleware.
package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

const (
	bearerPrefix   = "bearer "
	maxAuthLogBody = 2048
)

// Auth enforces Authorization: Bearer <token> using a constant-time comparison.
// Optional loggers receive sanitized request details when authentication fails.
func Auth(expectedToken string, loggers ...*slog.Logger) gin.HandlerFunc {
	expected := []byte(expectedToken)
	logger := slog.Default()
	if len(loggers) > 0 && loggers[0] != nil {
		logger = loggers[0]
	}

	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		trimmed := strings.TrimSpace(header)
		provided := ""
		reason := ""

		switch {
		case trimmed == "":
			reason = "missing_authorization_header"
		case len(trimmed) < len(bearerPrefix) || !strings.EqualFold(trimmed[:len(bearerPrefix)], bearerPrefix):
			if strings.EqualFold(firstField(trimmed), "bearer") {
				reason = "missing_space_after_bearer"
			} else {
				reason = "unsupported_authorization_scheme"
			}
		default:
			provided = strings.TrimSpace(trimmed[len(bearerPrefix):])
			switch {
			case provided == "":
				reason = "empty_bearer_token"
			case len(expected) == 0:
				reason = "server_auth_token_empty"
			case subtle.ConstantTimeCompare([]byte(provided), expected) != 1:
				reason = "token_mismatch"
			}
		}

		if reason != "" {
			logUnauthorized(c, logger, expectedToken, header, provided, reason)
			unauthorized(c)
			return
		}
		c.Next()
	}
}

func logUnauthorized(c *gin.Context, logger *slog.Logger, expectedToken, header, provided, reason string) {
	bodyPreview, bodyBytes, bodyTruncated := readBodyPreview(c.Request.Body, maxAuthLogBody)
	logger.Warn("unauthorized request",
		"reason", reason,
		"method", c.Request.Method,
		"path", c.Request.URL.RequestURI(),
		"client_ip", c.ClientIP(),
		"remote_addr", c.Request.RemoteAddr,
		"host", c.Request.Host,
		"user_agent", c.GetHeader("User-Agent"),
		"content_type", c.GetHeader("Content-Type"),
		"content_length", c.Request.ContentLength,
		"origin", c.GetHeader("Origin"),
		"referer", c.GetHeader("Referer"),
		"authorization_present", strings.TrimSpace(header) != "",
		"authorization_length", len(header),
		"authorization_scheme", authorizationSchemeForLog(header),
		"provided_token_length", len(provided),
		"provided_token_sha256_prefix", tokenFingerprint(provided),
		"expected_token_length", len(expectedToken),
		"expected_token_sha256_prefix", tokenFingerprint(expectedToken),
		"header_names", strings.Join(sortedHeaderNames(c.Request.Header), ","),
		"body", bodyPreview,
		"body_bytes_read", bodyBytes,
		"body_truncated", bodyTruncated,
	)
}

func unauthorized(c *gin.Context) {
	c.Header("WWW-Authenticate", `Bearer realm="LiveHub"`)
	c.AbortWithStatusJSON(http.StatusUnauthorized, model.Response{
		Code:    http.StatusUnauthorized,
		Message: "unauthorized",
	})
}

func firstField(value string) string {
	if fields := strings.Fields(value); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

// authorizationSchemeForLog never returns a raw token when the client forgot
// the "Bearer " prefix and sent the token as the first header field.
func authorizationSchemeForLog(header string) string {
	scheme := firstField(strings.TrimSpace(header))
	if scheme == "" {
		return ""
	}
	if len(scheme) > 16 || strings.ContainsAny(scheme, " \t\r\n") {
		return "<redacted>"
	}
	return scheme
}

func tokenFingerprint(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", sum[:8])
}

func readBodyPreview(body io.ReadCloser, limit int) (string, int, bool) {
	if body == nil {
		return "", 0, false
	}
	data, _ := io.ReadAll(io.LimitReader(body, int64(limit)+1))
	truncated := len(data) > limit
	if truncated {
		data = data[:limit]
	}
	return string(data), len(data), truncated
}

func sortedHeaderNames(header http.Header) []string {
	names := make([]string, 0, len(header))
	for name := range header {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
