// Package list implements the list notifications use case.
package list

import (
	"context"
	"log/slog"
	"math"

	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/inbound"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/outbound"
)

// Handler implements the ListNotificationsPort interface.
type Handler struct {
	repository outbound.NotificationRepository
	logger     *slog.Logger
}

// NewHandler creates a new list notifications handler.
func NewHandler(repo outbound.NotificationRepository, logger *slog.Logger) inbound.ListNotificationsPort {
	return &Handler{
		repository: repo,
		logger:     logger,
	}
}

// Execute retrieves a list of notifications based on filters.
func (h *Handler) Execute(ctx context.Context, request inbound.ListNotificationsRequest) (*inbound.ListNotificationsResponse, error) {
	// Apply defaults
	if request.Page < 1 {
		request.Page = 1
	}
	if request.PageSize < 1 {
		request.PageSize = 20
	}
	if request.PageSize > 100 {
		request.PageSize = 100
	}

	h.logger.Info("listing notifications",
		slog.Int("page", request.Page),
		slog.Int("page_size", request.PageSize),
		slog.String("recipient_id", request.RecipientID),
		slog.String("type", request.Type),
		slog.String("status", request.Status),
	)

	// Build filter
	filter := outbound.ListFilter{
		RecipientID: request.RecipientID,
		Type:        request.Type,
		Status:      request.Status,
		Page:        request.Page,
		PageSize:    request.PageSize,
	}

	// Execute query
	result, err := h.repository.List(ctx, filter)
	if err != nil {
		h.logger.Error("failed to list notifications", slog.Any("error", err))
		return nil, err
	}

	// Calculate total pages
	totalPages := 1
	if result.TotalCount > 0 {
		totalPages = int(math.Ceil(float64(result.TotalCount) / float64(request.PageSize)))
	}

	h.logger.Info("notifications listed successfully",
		slog.Int("count", len(result.Notifications)),
		slog.Int64("total", result.TotalCount),
	)

	return &inbound.ListNotificationsResponse{
		Notifications: result.Notifications,
		TotalCount:    result.TotalCount,
		Page:          request.Page,
		PageSize:      request.PageSize,
		TotalPages:    totalPages,
	}, nil
}