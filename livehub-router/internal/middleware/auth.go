// Package middleware contains the router's HTTP middleware.
package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

const bearerPrefix = "bearer "

// Auth enforces Authorization: Bearer <token> using a constant-time comparison.
func Auth(expectedToken string) gin.HandlerFunc {
	expected := []byte(expectedToken)

	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if len(header) <= len(bearerPrefix) || !strings.EqualFold(header[:len(bearerPrefix)], bearerPrefix) {
			unauthorized(c)
			return
		}
		provided := []byte(strings.TrimSpace(header[len(bearerPrefix):]))
		if len(expected) == 0 || subtle.ConstantTimeCompare(provided, expected) != 1 {
			unauthorized(c)
			return
		}
		c.Next()
	}
}

func unauthorized(c *gin.Context) {
	c.Header("WWW-Authenticate", `Bearer realm="LiveHub"`)
	c.AbortWithStatusJSON(http.StatusUnauthorized, model.Response{
		Code:    http.StatusUnauthorized,
		Message: "unauthorized",
	})
}
