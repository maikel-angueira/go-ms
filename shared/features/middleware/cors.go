// Package middleware provides reusable HTTP middleware for GIN.
package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
)

// CORSConfig holds CORS middleware configuration.
type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAge           time.Duration
}

// DefaultCORS returns default CORS configuration.
func DefaultCORS() CORSConfig {
	return CORSConfig{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}
}

// CORS returns a GIN middleware for CORS handling.
func CORS(config CORSConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		origin := ctx.Request.Header.Get("Origin")

		// Check if origin is allowed
		allowed := false
		for _, o := range config.AllowedOrigins {
			if o == "*" || o == origin {
				allowed = true
				break
			}
		}

		if allowed {
			ctx.Header("Access-Control-Allow-Origin", origin)
			if config.AllowedOrigins[0] == "*" {
				ctx.Header("Access-Control-Allow-Origin", "*")
			}
		}

		ctx.Header("Access-Control-Allow-Methods", joinStrings(config.AllowedMethods, ", "))
		ctx.Header("Access-Control-Allow-Headers", joinStrings(config.AllowedHeaders, ", "))
		ctx.Header("Access-Control-Allow-Credentials", boolToString(config.AllowCredentials))
		ctx.Header("Access-Control-Max-Age", config.MaxAge.String())

		// Handle preflight
		if ctx.Request.Method == "OPTIONS" {
			ctx.AbortWithStatus(204)
			return
		}

		ctx.Next()
	}
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}