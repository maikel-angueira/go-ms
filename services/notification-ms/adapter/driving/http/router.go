// Package http provides HTTP routing configuration.
package http

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driving/http/handler"
	"github.com/maikel.angueira/go-ms/shared/features/health"
	sharedMiddleware "github.com/maikel.angueira/go-ms/shared/features/middleware"
	"github.com/maikel.angueira/go-ms/shared/utils/logger"
)

// Router holds all HTTP handlers and middleware.
type Router struct {
	engine               *gin.Engine
	notificationHandler  *handler.NotificationHandler
	healthHandler        *health.Handler
	logger               *slog.Logger
}

// RouterConfig holds configuration for the router.
type RouterConfig struct {
	NotificationHandler *handler.NotificationHandler
	HealthHandler       *health.Handler
	Logger              *slog.Logger
	LogConfig           logger.Config
}

// NewRouter creates a new HTTP router with all routes configured.
func NewRouter(cfg RouterConfig) *Router {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()

	// Apply global middleware
	engine.Use(sharedMiddleware.Recovery(cfg.Logger))
	engine.Use(sharedMiddleware.Logging(cfg.Logger))
	engine.Use(sharedMiddleware.RequestID())
	engine.Use(sharedMiddleware.CORS(sharedMiddleware.DefaultCORS()))

	router := &Router{
		engine:              engine,
		notificationHandler: cfg.NotificationHandler,
		healthHandler:       cfg.HealthHandler,
		logger:              cfg.Logger,
	}

	router.setupRoutes()

	return router
}

// setupRoutes configures all application routes.
func (r *Router) setupRoutes() {
	// Health check routes
	r.healthHandler.Register(r.engine)

	// API routes
	api := r.engine.Group("/api/v1")
	{
		notifications := api.Group("/notifications")
		{
			notifications.POST("", r.notificationHandler.Create)
			notifications.GET("", r.notificationHandler.List)
			notifications.GET("/:id", r.notificationHandler.GetByID)
			notifications.PUT("/:id", r.notificationHandler.Update)
			notifications.DELETE("/:id", r.notificationHandler.Delete)
		}
	}
}

// Engine returns the underlying gin.Engine.
func (r *Router) Engine() *gin.Engine {
	return r.engine
}