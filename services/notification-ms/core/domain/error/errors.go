// Package error provides domain-specific errors for the notification service.
package error

import "fmt"

// DomainError represents a domain-specific error.
type DomainError struct {
	Code    string
	Message string
}

func (e DomainError) Error() string {
	return e.Message
}

// IsNotFound checks if the error is a not found error.
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(DomainError); ok {
		return e.Code == "NOT_FOUND"
	}
	return false
}

// IsValidationError checks if the error is a validation error.
func IsValidationError(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(DomainError); ok {
		return e.Code == "VALIDATION_ERROR"
	}
	return false
}

// IsInvalidState checks if the error is an invalid state error.
func IsInvalidState(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(DomainError); ok {
		return e.Code == "INVALID_STATE"
	}
	return false
}

// NewNotFoundError creates a new not found error.
func NewNotFoundError(resource string) error {
	return DomainError{
		Code:    "NOT_FOUND",
		Message: fmt.Sprintf("%s not found", resource),
	}
}

// NewValidationError creates a new validation error.
func NewValidationError(field, message string) error {
	return DomainError{
		Code:    "VALIDATION_ERROR",
		Message: fmt.Sprintf("validation error for field '%s': %s", field, message),
	}
}

// NewInvalidStateError creates a new invalid state error.
func NewInvalidStateError(message string) error {
	return DomainError{
		Code:    "INVALID_STATE",
		Message: message,
	}
}

// NewAlreadyExistsError creates a new already exists error.
func NewAlreadyExistsError(resource string) error {
	return DomainError{
		Code:    "ALREADY_EXISTS",
		Message: fmt.Sprintf("%s already exists", resource),
	}
}