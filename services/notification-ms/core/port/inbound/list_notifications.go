package inbound

import (
	"context"

	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/entity"
)

// ListNotificationsPort defines the interface for listing notifications.
type ListNotificationsPort interface {
	// Execute retrieves a list of notifications based on filters.
	Execute(ctx context.Context, request ListNotificationsRequest) (*ListNotificationsResponse, error)
}

// ListNotificationsRequest contains the filters for listing notifications.
type ListNotificationsRequest struct {
	RecipientID string `form:"recipient_id"`
	Type        string `form:"type" validate:"omitempty,oneof=email sms push in_app"`
	Status      string `form:"status" validate:"omitempty,oneof=pending sent failed read"`
	Page        int    `form:"page"`
	PageSize    int    `form:"page_size"`
}

// ListNotificationsResponse contains the paginated list of notifications.
type ListNotificationsResponse struct {
	Notifications []*entity.Notification `json:"notifications"`
	TotalCount    int64                  `json:"total_count"`
	Page          int                    `json:"page"`
	PageSize      int                    `json:"page_size"`
	TotalPages    int                    `json:"total_pages"`
}