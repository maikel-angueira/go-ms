// Package update implements the update notification use case.
package update

import (
	"context"
	"errors"
	"log/slog"

	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/inbound"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/outbound"
)

// Handler implements the UpdateNotificationPort interface.
type Handler struct {
	repository outbound.NotificationRepository
	logger     *slog.Logger
}

// NewHandler creates a new update notification handler.
func NewHandler(repo outbound.NotificationRepository, logger *slog.Logger) inbound.UpdateNotificationPort {
	return &Handler{
		repository: repo,
		logger:     logger,
	}
}

// Execute updates an existing notification.
func (h *Handler) Execute(ctx context.Context, request inbound.UpdateNotificationRequest) (*inbound.UpdateNotificationResponse, error) {
	h.logger.Info("updating notification", slog.String("id", request.ID.String()))

	// Get existing notification
	notification, err := h.repository.GetByID(ctx, request.ID)
	if err != nil {
		h.logger.Error("failed to get notification for update", slog.String("id", request.ID.String()), slog.Any("error", err))
		return nil, err
	}

	if notification == nil {
		h.logger.Warn("notification not found for update", slog.String("id", request.ID.String()))
		return nil, errors.New("notification not found")
	}

	// Update fields if provided
	updated := false
	if request.Title != nil {
		if err := notification.UpdateTitle(*request.Title); err != nil {
			h.logger.Error("failed to update title", slog.Any("error", err))
			return nil, err
		}
		updated = true
	}

	if request.Message != nil {
		if err := notification.UpdateMessage(*request.Message); err != nil {
			h.logger.Error("failed to update message", slog.Any("error", err))
			return nil, err
		}
		updated = true
	}

	if !updated {
		h.logger.Info("no fields to update", slog.String("id", request.ID.String()))
		return &inbound.UpdateNotificationResponse{
			Notification: notification,
		}, nil
	}

	// Persist changes
	if err := h.repository.Update(ctx, notification); err != nil {
		h.logger.Error("failed to update notification", slog.String("id", request.ID.String()), slog.Any("error", err))
		return nil, err
	}

	h.logger.Info("notification updated successfully", slog.String("id", notification.ID().String()))

	return &inbound.UpdateNotificationResponse{
		Notification: notification,
	}, nil
}