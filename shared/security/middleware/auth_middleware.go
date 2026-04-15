// Package middleware provides authentication middleware for GIN.
package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/maikel.angueira/go-ms/shared/security/jwt"
	"github.com/maikel.angueira/go-ms/shared/utils/response"
)

// contextKey is used to store claims in the context.
const contextKey = "jwt_claims"

// AuthMiddleware provides JWT authentication middleware.
type AuthMiddleware struct {
	tokenService *jwt.TokenService
}

// NewAuthMiddleware creates a new AuthMiddleware.
func NewAuthMiddleware(tokenService *jwt.TokenService) *AuthMiddleware {
	return &AuthMiddleware{
		tokenService: tokenService,
	}
}

// Authenticate returns a middleware that validates JWT tokens.
func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(ctx, "missing authorization header")
			ctx.Abort()
			return
		}

		bearerPrefix := "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			response.Unauthorized(ctx, "invalid authorization header format")
			ctx.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, bearerPrefix)
		claims, err := m.tokenService.ValidateToken(tokenString)
		if err != nil {
			response.Unauthorized(ctx, "invalid or expired token")
			ctx.Abort()
			return
		}

		// Store claims in context
		ctx.Set(contextKey, claims)
		ctx.Next()
	}
}

// GetClaims retrieves JWT claims from the context.
func GetClaims(ctx *gin.Context) (*jwt.Claims, bool) {
	claims, exists := ctx.Get(contextKey)
	if !exists {
		return nil, false
	}

	c, ok := claims.(*jwt.Claims)
	return c, ok
}

// RequireRole returns a middleware that requires specific roles.
func (m *AuthMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		claims, exists := GetClaims(ctx)
		if !exists {
			response.Unauthorized(ctx, "authentication required")
			ctx.Abort()
			return
		}

		if !claims.HasAnyRole(roles...) {
			response.Forbidden(ctx, "insufficient permissions")
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

// Optional returns a middleware that validates tokens if present but doesn't require them.
func (m *AuthMiddleware) Optional() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.Next()
			return
		}

		bearerPrefix := "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			ctx.Next()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, bearerPrefix)
		claims, err := m.tokenService.ValidateToken(tokenString)
		if err == nil {
			ctx.Set(contextKey, claims)
		}

		ctx.Next()
	}
}