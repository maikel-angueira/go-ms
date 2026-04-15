package inbound

import (
	"context"

	"github.com/google/uuid"
)

// DeleteNotificationPort defines the interface for deleting notifications.
type DeleteNotificationPort interface {
	// Execute deletes a notification by its ID.
	Execute(ctx context.Context, request DeleteNotificationRequest) (*DeleteNotificationResponse, error)
}

// DeleteNotificationRequest contains the data needed to delete a notification.
type DeleteNotificationRequest struct {
	ID uuid.UUID `uri:"id" validate:"required,uuid"`
}

// DeleteNotificationResponse contains the result of deleting a notification.
type DeleteNotificationResponse struct {
	Deleted bool `json:"deleted"`
}