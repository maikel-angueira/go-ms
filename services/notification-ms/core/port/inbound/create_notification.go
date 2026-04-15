// Package inbound contains inbound port interfaces (driving ports) for the notification service.
package inbound

import (
	"context"

	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/entity"
)

// CreateNotificationPort defines the interface for creating notifications.
// This is an inbound port called by driving adapters (e.g., HTTP handlers).
type CreateNotificationPort interface {
	// Execute creates a new notification.
	Execute(ctx context.Context, request CreateNotificationRequest) (*CreateNotificationResponse, error)
}

// CreateNotificationRequest contains the data needed to create a notification.
type CreateNotificationRequest struct {
	Title       string `json:"title" validate:"required,max=255"`
	Message     string `json:"message" validate:"required,max=4000"`
	Type        string `json:"type" validate:"required,oneof=email sms push in_app"`
	RecipientID string `json:"recipient_id" validate:"required"`
}

// CreateNotificationResponse contains the result of creating a notification.
type CreateNotificationResponse struct {
	Notification *entity.Notification `json:"notification"`
}