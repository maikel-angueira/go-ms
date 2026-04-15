// Package getbyid implements the get notification by ID use case.
package getbyid

import (
	"context"
	"errors"
	"log/slog"

	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/inbound"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/outbound"
)

// Handler implements the GetNotificationPort interface.
type Handler struct {
	repository outbound.NotificationRepository
	logger     *slog.Logger
}

// NewHandler creates a new get notification handler.
func NewHandler(repo outbound.NotificationRepository, logger *slog.Logger) inbound.GetNotificationPort {
	return &Handler{
		repository: repo,
		logger:     logger,
	}
}

// Execute retrieves a notification by its ID.
func (h *Handler) Execute(ctx context.Context, request inbound.GetNotificationRequest) (*inbound.GetNotificationResponse, error) {
	h.logger.Info("getting notification by ID", slog.String("id", request.ID.String()))

	notification, err := h.repository.GetByID(ctx, request.ID)
	if err != nil {
		h.logger.Error("failed to get notification", slog.String("id", request.ID.String()), slog.Any("error", err))
		return nil, err
	}

	if notification == nil {
		h.logger.Warn("notification not found", slog.String("id", request.ID.String()))
		return nil, errors.New("notification not found")
	}

	h.logger.Info("notification retrieved successfully", slog.String("id", notification.ID().String()))

	return &inbound.GetNotificationResponse{
		Notification: notification,
	}, nil
}