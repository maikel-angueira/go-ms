// Package entity contains domain entities for the notification service.
package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/event"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/valueobject"
)

// Notification represents a notification entity in the domain.
type Notification struct {
	id          uuid.UUID
	title       string
	message     string
	nType       valueobject.NotificationType
	status      valueobject.NotificationStatus
	recipientID string
	createdAt   time.Time
	updatedAt   time.Time
	events      []event.DomainEvent
}

// NewNotification creates a new notification entity.
func NewNotification(title, message, recipientID string, nType valueobject.NotificationType) (*Notification, error) {
	if err := validateNotification(title, message, recipientID); err != nil {
		return nil, err
	}

	now := time.Now()
	n := &Notification{
		id:          uuid.New(),
		title:       title,
		message:     message,
		nType:       nType,
		status:      valueobject.MustNotificationStatus(valueobject.StatusPending),
		recipientID: recipientID,
		createdAt:   now,
		updatedAt:   now,
		events:      make([]event.DomainEvent, 0),
	}

	n.addEvent(event.NewNotificationCreated(n.id, title, message, nType.String(), recipientID))
	return n, nil
}

// Reconstitute creates a notification from existing data (used by repository).
func Reconstitute(id uuid.UUID, title, message string, nType valueobject.NotificationType, status valueobject.NotificationStatus, recipientID string, createdAt, updatedAt time.Time) *Notification {
	return &Notification{
		id:          id,
		title:       title,
		message:     message,
		nType:       nType,
		status:      status,
		recipientID: recipientID,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		events:      make([]event.DomainEvent, 0),
	}
}

// validateNotification validates notification fields.
func validateNotification(title, message, recipientID string) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}
	if len(title) > 255 {
		return errors.New("title cannot exceed 255 characters")
	}
	if message == "" {
		return errors.New("message cannot be empty")
	}
	if len(message) > 4000 {
		return errors.New("message cannot exceed 4000 characters")
	}
	if recipientID == "" {
		return errors.New("recipient_id cannot be empty")
	}
	return nil
}

// ID returns the notification ID.
func (n *Notification) ID() uuid.UUID {
	return n.id
}

// Title returns the notification title.
func (n *Notification) Title() string {
	return n.title
}

// Message returns the notification message.
func (n *Notification) Message() string {
	return n.message
}

// Type returns the notification type.
func (n *Notification) Type() valueobject.NotificationType {
	return n.nType
}

// Status returns the notification status.
func (n *Notification) Status() valueobject.NotificationStatus {
	return n.status
}

// RecipientID returns the recipient ID.
func (n *Notification) RecipientID() string {
	return n.recipientID
}

// CreatedAt returns the creation timestamp.
func (n *Notification) CreatedAt() time.Time {
	return n.createdAt
}

// UpdatedAt returns the last update timestamp.
func (n *Notification) UpdatedAt() time.Time {
	return n.updatedAt
}

// UpdateTitle updates the notification title.
func (n *Notification) UpdateTitle(title string) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}
	if len(title) > 255 {
		return errors.New("title cannot exceed 255 characters")
	}
	n.title = title
	n.updatedAt = time.Now()
	n.addEvent(event.NewNotificationUpdated(n.id, "title", title))
	return nil
}

// UpdateMessage updates the notification message.
func (n *Notification) UpdateMessage(message string) error {
	if message == "" {
		return errors.New("message cannot be empty")
	}
	if len(message) > 4000 {
		return errors.New("message cannot exceed 4000 characters")
	}
	n.message = message
	n.updatedAt = time.Now()
	n.addEvent(event.NewNotificationUpdated(n.id, "message", message))
	return nil
}

// MarkAsSent marks the notification as sent.
func (n *Notification) MarkAsSent() error {
	sentStatus := valueobject.MustNotificationStatus(valueobject.StatusSent)
	if n.status.Equals(sentStatus) {
		return errors.New("notification already sent")
	}
	pendingStatus := valueobject.MustNotificationStatus(valueobject.StatusPending)
	n.status = sentStatus
	n.updatedAt = time.Now()
	n.addEvent(event.NewNotificationStatusChanged(n.id, pendingStatus.String(), sentStatus.String()))
	return nil
}

// MarkAsFailed marks the notification as failed.
func (n *Notification) MarkAsFailed() {
	failedStatus := valueobject.MustNotificationStatus(valueobject.StatusFailed)
	oldStatus := n.status.String()
	n.status = failedStatus
	n.updatedAt = time.Now()
	n.addEvent(event.NewNotificationStatusChanged(n.id, oldStatus, failedStatus.String()))
}

// MarkAsRead marks the notification as read.
func (n *Notification) MarkAsRead() error {
	sentStatus := valueobject.MustNotificationStatus(valueobject.StatusSent)
	if !n.status.Equals(sentStatus) {
		return errors.New("notification must be sent before it can be read")
	}
	readStatus := valueobject.MustNotificationStatus(valueobject.StatusRead)
	n.status = readStatus
	n.updatedAt = time.Now()
	n.addEvent(event.NewNotificationStatusChanged(n.id, sentStatus.String(), readStatus.String()))
	return nil
}

// addEvent adds a domain event to the notification.
func (n *Notification) addEvent(e event.DomainEvent) {
	n.events = append(n.events, e)
}

// Events returns and clears the pending domain events.
func (n *Notification) Events() []event.DomainEvent {
	events := n.events
	n.events = make([]event.DomainEvent, 0)
	return events
}

// Delete marks the notification for deletion and raises a deletion event.
func (n *Notification) Delete() {
	n.addEvent(event.NewNotificationDeleted(n.id))
}