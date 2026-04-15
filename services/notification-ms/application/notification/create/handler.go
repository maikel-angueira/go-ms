// Package create implements the create notification use case.
package create

import (
	"context"
	"log/slog"

	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/entity"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/valueobject"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/inbound"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/outbound"
)

// Handler implements the CreateNotificationPort interface.
type Handler struct {
	repository outbound.NotificationRepository
	logger     *slog.Logger
}

// NewHandler creates a new create notification handler.
func NewHandler(repo outbound.NotificationRepository, logger *slog.Logger) inbound.CreateNotificationPort {
	return &Handler{
		repository: repo,
		logger:     logger,
	}
}

// Execute creates a new notification.
func (h *Handler) Execute(ctx context.Context, request inbound.CreateNotificationRequest) (*inbound.CreateNotificationResponse, error) {
	h.logger.Info("creating notification", slog.String("title", request.Title), slog.String("type", request.Type))

	// Create value object for type
	nType, err := valueobject.NewNotificationType(request.Type)
	if err != nil {
		h.logger.Error("invalid notification type", slog.String("type", request.Type), slog.Any("error", err))
		return nil, err
	}

	// Create domain entity
	notification, err := entity.NewNotification(request.Title, request.Message, request.RecipientID, nType)
	if err != nil {
		h.logger.Error("failed to create notification entity", slog.Any("error", err))
		return nil, err
	}

	// Persist the notification
	if err := h.repository.Create(ctx, notification); err != nil {
		h.logger.Error("failed to persist notification", slog.Any("error", err))
		return nil, err
	}

	h.logger.Info("notification created successfully", slog.String("id", notification.ID().String()))

	return &inbound.CreateNotificationResponse{
		Notification: notification,
	}, nil
}