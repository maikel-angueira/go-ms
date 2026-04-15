package inbound

import (
	"context"

	"github.com/google/uuid"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/entity"
)

// UpdateNotificationPort defines the interface for updating notifications.
type UpdateNotificationPort interface {
	// Execute updates an existing notification.
	Execute(ctx context.Context, request UpdateNotificationRequest) (*UpdateNotificationResponse, error)
}

// UpdateNotificationRequest contains the data needed to update a notification.
type UpdateNotificationRequest struct {
	ID      uuid.UUID `uri:"id" validate:"required,uuid"`
	Title   *string   `json:"title,omitempty" validate:"omitempty,max=255"`
	Message *string   `json:"message,omitempty" validate:"omitempty,max=4000"`
}

// UpdateNotificationResponse contains the result of updating a notification.
type UpdateNotificationResponse struct {
	Notification *entity.Notification `json:"notification"`
}