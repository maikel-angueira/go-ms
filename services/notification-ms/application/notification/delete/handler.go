// Package delete implements the delete notification use case.
package delete

import (
	"context"
	"errors"
	"log/slog"

	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/inbound"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/outbound"
)

// Handler implements the DeleteNotificationPort interface.
type Handler struct {
	repository outbound.NotificationRepository
	logger     *slog.Logger
}

// NewHandler creates a new delete notification handler.
func NewHandler(repo outbound.NotificationRepository, logger *slog.Logger) inbound.DeleteNotificationPort {
	return &Handler{
		repository: repo,
		logger:     logger,
	}
}

// Execute deletes a notification by its ID.
func (h *Handler) Execute(ctx context.Context, request inbound.DeleteNotificationRequest) (*inbound.DeleteNotificationResponse, error) {
	h.logger.Info("deleting notification", slog.String("id", request.ID.String()))

	// Check if notification exists
	notification, err := h.repository.GetByID(ctx, request.ID)
	if err != nil {
		h.logger.Error("failed to get notification for deletion", slog.String("id", request.ID.String()), slog.Any("error", err))
		return nil, err
	}

	if notification == nil {
		h.logger.Warn("notification not found for deletion", slog.String("id", request.ID.String()))
		return nil, errors.New("notification not found")
	}

	// Delete the notification
	if err := h.repository.Delete(ctx, request.ID); err != nil {
		h.logger.Error("failed to delete notification", slog.String("id", request.ID.String()), slog.Any("error", err))
		return nil, err
	}

	h.logger.Info("notification deleted successfully", slog.String("id", request.ID.String()))

	return &inbound.DeleteNotificationResponse{
		Deleted: true,
	}, nil
}