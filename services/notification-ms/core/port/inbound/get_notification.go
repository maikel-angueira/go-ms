package inbound

import (
	"context"

	"github.com/google/uuid"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/entity"
)

// GetNotificationPort defines the interface for retrieving a single notification.
type GetNotificationPort interface {
	// Execute retrieves a notification by its ID.
	Execute(ctx context.Context, request GetNotificationRequest) (*GetNotificationResponse, error)
}

// GetNotificationRequest contains the data needed to retrieve a notification.
type GetNotificationRequest struct {
	ID uuid.UUID `uri:"id" validate:"required,uuid"`
}

// GetNotificationResponse contains the retrieved notification.
type GetNotificationResponse struct {
	Notification *entity.Notification `json:"notification"`
}