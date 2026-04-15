// Package model contains GORM database models for the notification service.
package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// NotificationModel is the GORM model for notifications table.
type NotificationModel struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Title       string         `gorm:"type:varchar(255);not null"`
	Message     string         `gorm:"type:text;not null"`
	Type        string         `gorm:"type:varchar(50);not null"`
	Status      string         `gorm:"type:varchar(50);not null;default:'pending'"`
	RecipientID string         `gorm:"type:varchar(255);not null;index:idx_notifications_recipient_id"`
	CreatedAt   time.Time      `gorm:"not null;default:now()"`
	UpdatedAt   time.Time      `gorm:"not null;default:now()"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

// TableName specifies the table name for NotificationModel.
func (NotificationModel) TableName() string {
	return "notifications"
}