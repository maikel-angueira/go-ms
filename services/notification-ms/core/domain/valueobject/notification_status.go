package valueobject

import "fmt"

// NotificationStatus represents the status of a notification.
type NotificationStatus struct {
	value string
}

// Notification status constants.
const (
	StatusPending = "pending"
	StatusSent    = "sent"
	StatusFailed  = "failed"
	StatusRead    = "read"
)

var validStatuses = map[string]bool{
	StatusPending: true,
	StatusSent:    true,
	StatusFailed:  true,
	StatusRead:    true,
}

// NewNotificationStatus creates a valid NotificationStatus.
func NewNotificationStatus(value string) (NotificationStatus, error) {
	if !validStatuses[value] {
		return NotificationStatus{}, fmt.Errorf("invalid notification status: %s", value)
	}
	return NotificationStatus{value: value}, nil
}

// MustNotificationStatus creates a NotificationStatus or panics.
func MustNotificationStatus(value string) NotificationStatus {
	s, err := NewNotificationStatus(value)
	if err != nil {
		panic(err)
	}
	return s
}

// String returns the string representation.
func (s NotificationStatus) String() string {
	return s.value
}

// Equals compares two notification statuses.
func (s NotificationStatus) Equals(other NotificationStatus) bool {
	return s.value == other.value
}

// IsValid checks if the notification status is valid.
func (s NotificationStatus) IsValid() bool {
	return validStatuses[s.value]
}

// CanTransitionTo checks if the status can transition to the target status.
func (s NotificationStatus) CanTransitionTo(target NotificationStatus) bool {
	transitions := map[string][]string{
		StatusPending: {StatusSent, StatusFailed},
		StatusSent:    {StatusRead},
		StatusFailed:  {},
		StatusRead:    {},
	}

	allowed, exists := transitions[s.value]
	if !exists {
		return false
	}

	for _, t := range allowed {
		if t == target.value {
			return true
		}
	}
	return false
}