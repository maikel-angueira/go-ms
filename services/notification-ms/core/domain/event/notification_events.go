// Package event provides domain events for the notification service.
package event

import (
	"time"

	"github.com/google/uuid"
)

// DomainEvent represents a domain event.
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
	AggregateID() uuid.UUID
}

// NotificationCreated is raised when a notification is created.
type NotificationCreated struct {
	NotificationID uuid.UUID `json:"notification_id"`
	Title          string    `json:"title"`
	Message        string    `json:"message"`
	Type           string    `json:"type"`
	RecipientID    string    `json:"recipient_id"`
	OccurredTime   time.Time `json:"occurred_at"`
}

// EventName returns the event name.
func (e NotificationCreated) EventName() string {
	return "notification.created"
}

// OccurredAt returns when the event occurred.
func (e NotificationCreated) OccurredAt() time.Time {
	return e.OccurredTime
}

// AggregateID returns the aggregate ID.
func (e NotificationCreated) AggregateID() uuid.UUID {
	return e.NotificationID
}

// NewNotificationCreated creates a new NotificationCreated event.
func NewNotificationCreated(id uuid.UUID, title, message, nType, recipientID string) DomainEvent {
	return NotificationCreated{
		NotificationID: id,
		Title:          title,
		Message:        message,
		Type:           nType,
		RecipientID:    recipientID,
		OccurredTime:   time.Now(),
	}
}

// NotificationUpdated is raised when a notification is updated.
type NotificationUpdated struct {
	NotificationID uuid.UUID `json:"notification_id"`
	Field          string    `json:"field"`
	Value          string    `json:"value"`
	OccurredTime   time.Time `json:"occurred_at"`
}

// EventName returns the event name.
func (e NotificationUpdated) EventName() string {
	return "notification.updated"
}

// OccurredAt returns when the event occurred.
func (e NotificationUpdated) OccurredAt() time.Time {
	return e.OccurredTime
}

// AggregateID returns the aggregate ID.
func (e NotificationUpdated) AggregateID() uuid.UUID {
	return e.NotificationID
}

// NewNotificationUpdated creates a new NotificationUpdated event.
func NewNotificationUpdated(id uuid.UUID, field, value string) DomainEvent {
	return NotificationUpdated{
		NotificationID: id,
		Field:          field,
		Value:          value,
		OccurredTime:   time.Now(),
	}
}

// NotificationStatusChanged is raised when a notification status changes.
type NotificationStatusChanged struct {
	NotificationID uuid.UUID `json:"notification_id"`
	OldStatus      string    `json:"old_status"`
	NewStatus      string    `json:"new_status"`
	OccurredTime   time.Time `json:"occurred_at"`
}

// EventName returns the event name.
func (e NotificationStatusChanged) EventName() string {
	return "notification.status_changed"
}

// OccurredAt returns when the event occurred.
func (e NotificationStatusChanged) OccurredAt() time.Time {
	return e.OccurredTime
}

// AggregateID returns the aggregate ID.
func (e NotificationStatusChanged) AggregateID() uuid.UUID {
	return e.NotificationID
}

// NewNotificationStatusChanged creates a new NotificationStatusChanged event.
func NewNotificationStatusChanged(id uuid.UUID, oldStatus, newStatus string) DomainEvent {
	return NotificationStatusChanged{
		NotificationID: id,
		OldStatus:      oldStatus,
		NewStatus:      newStatus,
		OccurredTime:   time.Now(),
	}
}

// NotificationDeleted is raised when a notification is deleted.
type NotificationDeleted struct {
	NotificationID uuid.UUID `json:"notification_id"`
	OccurredTime   time.Time `json:"occurred_at"`
}

// EventName returns the event name.
func (e NotificationDeleted) EventName() string {
	return "notification.deleted"
}

// OccurredAt returns when the event occurred.
func (e NotificationDeleted) OccurredAt() time.Time {
	return e.OccurredTime
}

// AggregateID returns the aggregate ID.
func (e NotificationDeleted) AggregateID() uuid.UUID {
	return e.NotificationID
}

// NewNotificationDeleted creates a new NotificationDeleted event.
func NewNotificationDeleted(id uuid.UUID) DomainEvent {
	return NotificationDeleted{
		NotificationID: id,
		OccurredTime:   time.Now(),
	}
}