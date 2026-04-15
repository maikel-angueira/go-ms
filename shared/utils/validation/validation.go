// Package validation provides request validation utilities.
package validation

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator is a reusable validator instance.
var Validator = validator.New()

// init configures the validator with custom validations.
func init() {
	Validator.RegisterAlias("password", "min=8,max=100")
}

// Error represents a single validation error.
type Error struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Errors is a collection of validation errors.
type Errors struct {
	Errors []Error `json:"errors"`
}

// Error implements the error interface.
func (e Errors) Error() string {
	var msgs []string
	for _, err := range e.Errors {
		msgs = append(msgs, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return strings.Join(msgs, "; ")
}

// HasErrors returns true if there are validation errors.
func (e Errors) HasErrors() bool {
	return len(e.Errors) > 0
}

// ValidateStruct validates a struct and returns a formatted error response.
func ValidateStruct(s any) error {
	err := Validator.Struct(s)
	if err == nil {
		return nil
	}

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return err
	}

	var errors Errors
	for _, fieldErr := range validationErrors {
		errors.Errors = append(errors.Errors, Error{
			Field:   fieldErr.Field(),
			Message: formatError(fieldErr),
		})
	}

	if errors.HasErrors() {
		return errors
	}
	return nil
}

// formatError creates a human-readable error message for a validation error.
func formatError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "this field is required"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", fe.Param())
	case "email":
		return "must be a valid email address"
	case "uuid":
		return "must be a valid UUID"
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	case "gt":
		return fmt.Sprintf("must be greater than %s", fe.Param())
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", fe.Param())
	case "lt":
		return fmt.Sprintf("must be less than %s", fe.Param())
	case "lte":
		return fmt.Sprintf("must be less than or equal to %s", fe.Param())
	default:
		return fmt.Sprintf("failed validation: %s", fe.Tag())
	}
}