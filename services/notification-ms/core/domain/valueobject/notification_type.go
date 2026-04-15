// Package valueobject contains value objects for the notification domain.
package valueobject

import "fmt"

// NotificationType represents the type of notification.
type NotificationType struct {
	value string
}

// Notification type constants.
const (
	TypeEmail = "email"
	TypeSMS   = "sms"
	TypePush  = "push"
	TypeInApp = "in_app"
)

var validTypes = map[string]bool{
	TypeEmail: true,
	TypeSMS:   true,
	TypePush:  true,
	TypeInApp: true,
}

// NewNotificationType creates a valid NotificationType.
func NewNotificationType(value string) (NotificationType, error) {
	if !validTypes[value] {
		return NotificationType{}, fmt.Errorf("invalid notification type: %s", value)
	}
	return NotificationType{value: value}, nil
}

// MustNotificationType creates a NotificationType or panics.
func MustNotificationType(value string) NotificationType {
	n, err := NewNotificationType(value)
	if err != nil {
		panic(err)
	}
	return n
}

// String returns the string representation.
func (n NotificationType) String() string {
	return n.value
}

// Equals compares two notification types.
func (n NotificationType) Equals(other NotificationType) bool {
	return n.value == other.value
}

// IsValid checks if the notification type is valid.
func (n NotificationType) IsValid() bool {
	return validTypes[n.value]
}