// Package response provides standardized HTTP response helpers.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response is a standardized API response structure.
type Response[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// OK sends a successful response with data.
func OK[T any](ctx *gin.Context, data T) {
	ctx.JSON(http.StatusOK, Response[T]{
		Success: true,
		Data:    data,
	})
}

// OKWithMessage sends a successful response with a custom message.
func OKWithMessage[T any](ctx *gin.Context, message string, data T) {
	ctx.JSON(http.StatusOK, Response[T]{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Created sends a created response with data.
func Created[T any](ctx *gin.Context, data T) {
	ctx.JSON(http.StatusCreated, Response[T]{
		Success: true,
		Data:    data,
	})
}

// NoContent sends a no content response.
func NoContent(ctx *gin.Context) {
	ctx.Status(http.StatusNoContent)
}

// BadRequest sends a bad request error response.
func BadRequest(ctx *gin.Context, err string) {
	ctx.JSON(http.StatusBadRequest, Response[any]{
		Success: false,
		Error:   err,
	})
}

// NotFound sends a not found error response.
func NotFound(ctx *gin.Context, resource string) {
	ctx.JSON(http.StatusNotFound, Response[any]{
		Success: false,
		Error:   resource + " not found",
	})
}

// Unauthorized sends an unauthorized error response.
func Unauthorized(ctx *gin.Context, err string) {
	if err == "" {
		err = "unauthorized"
	}
	ctx.JSON(http.StatusUnauthorized, Response[any]{
		Success: false,
		Error:   err,
	})
}

// Forbidden sends a forbidden error response.
func Forbidden(ctx *gin.Context, err string) {
	if err == "" {
		err = "forbidden"
	}
	ctx.JSON(http.StatusForbidden, Response[any]{
		Success: false,
		Error:   err,
	})
}

// InternalError sends an internal server error response.
func InternalError(ctx *gin.Context, err string) {
	ctx.JSON(http.StatusInternalServerError, Response[any]{
		Success: false,
		Error:   err,
	})
}

// ValidationError sends a validation error response with details.
func ValidationError(ctx *gin.Context, err string, details any) {
	ctx.JSON(http.StatusUnprocessableEntity, Response[any]{
		Success: false,
		Error:   err,
		Data:    details,
	})
}