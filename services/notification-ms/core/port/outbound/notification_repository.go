// Package outbound contains outbound port interfaces (driven ports) for the notification service.
package outbound

import (
	"context"

	"github.com/google/uuid"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/entity"
)

// NotificationRepository defines the interface for notification persistence.
// This is an outbound port implemented by driven adapters (e.g., GORM repository).
type NotificationRepository interface {
	// Create persists a new notification.
	Create(ctx context.Context, notification *entity.Notification) error

	// GetByID retrieves a notification by its ID.
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Notification, error)

	// List retrieves notifications with optional filtering and pagination.
	List(ctx context.Context, filter ListFilter) (*ListResult, error)

	// Update updates an existing notification.
	Update(ctx context.Context, notification *entity.Notification) error

	// Delete removes a notification by its ID.
	Delete(ctx context.Context, id uuid.UUID) error
}

// ListFilter provides filtering options for listing notifications.
type ListFilter struct {
	RecipientID string
	Type        string
	Status      string
	Page        int
	PageSize    int
}

// ListResult contains the paginated notification list.
type ListResult struct {
	Notifications []*entity.Notification
	TotalCount    int64
}