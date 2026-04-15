// Package health provides health check handlers for microservices.
package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Status represents the health status of the service.
type Status struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Version   string `json:"version,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// Handler provides health check endpoints.
type Handler struct {
	service string
	version string
}

// NewHandler creates a new health handler.
func NewHandler(service, version string) *Handler {
	return &Handler{
		service: service,
		version: version,
	}
}

// Register routes the health endpoints.
func (h *Handler) Register(r *gin.Engine) {
	r.GET("/health", h.Check)
	r.GET("/health/live", h.Live)
	r.GET("/health/ready", h.Ready)
}

// Check returns detailed health information.
func (h *Handler) Check(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, Status{
		Status:    "healthy",
		Service:   h.service,
		Version:   h.version,
		Timestamp: ctx.GetTime("start").Unix(),
	})
}

// Live returns liveness probe status.
func (h *Handler) Live(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "alive"})
}

// Ready returns readiness probe status.
func (h *Handler) Ready(ctx *gin.Context) {
	// TODO: Add dependency checks (database, etc.)
	ctx.JSON(http.StatusOK, gin.H{"status": "ready"})
}