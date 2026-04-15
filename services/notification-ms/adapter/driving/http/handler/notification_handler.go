// Package handler contains HTTP handlers that delegate to inbound ports.
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/inbound"
	"github.com/maikel.angueira/go-ms/shared/utils/response"
	"github.com/maikel.angueira/go-ms/shared/utils/validation"
)

// NotificationHandler handles HTTP requests for notifications.
type NotificationHandler struct {
	createPort inbound.CreateNotificationPort
	getPort    inbound.GetNotificationPort
	listPort   inbound.ListNotificationsPort
	updatePort inbound.UpdateNotificationPort
	deletePort inbound.DeleteNotificationPort
}

// NewNotificationHandler creates a new notification handler.
func NewNotificationHandler(
	createPort inbound.CreateNotificationPort,
	getPort inbound.GetNotificationPort,
	listPort inbound.ListNotificationsPort,
	updatePort inbound.UpdateNotificationPort,
	deletePort inbound.DeleteNotificationPort,
) *NotificationHandler {
	return &NotificationHandler{
		createPort: createPort,
		getPort:    getPort,
		listPort:   listPort,
		updatePort: updatePort,
		deletePort: deletePort,
	}
}

// Create handles POST /api/v1/notifications
func (h *NotificationHandler) Create(ctx *gin.Context) {
	var req inbound.CreateNotificationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}

	if err := validation.ValidateStruct(req); err != nil {
		if validationErr, ok := err.(validation.Errors); ok {
			response.ValidationError(ctx, "validation failed", validationErr.Errors)
		} else {
			response.BadRequest(ctx, err.Error())
		}
		return
	}

	result, err := h.createPort.Execute(ctx, req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Created(ctx, result.Notification)
}

// GetByID handles GET /api/v1/notifications/:id
func (h *NotificationHandler) GetByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(ctx, "invalid notification ID")
		return
	}

	req := inbound.GetNotificationRequest{ID: id}
	if err := validation.ValidateStruct(req); err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	result, err := h.getPort.Execute(ctx, req)
	if err != nil {
		response.NotFound(ctx, "notification")
		return
	}

	response.OK(ctx, result.Notification)
}

// List handles GET /api/v1/notifications
func (h *NotificationHandler) List(ctx *gin.Context) {
	var req inbound.ListNotificationsRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.BadRequest(ctx, "invalid query parameters")
		return
	}

	if err := validation.ValidateStruct(req); err != nil {
		if validationErr, ok := err.(validation.Errors); ok {
			response.ValidationError(ctx, "validation failed", validationErr.Errors)
		} else {
			response.BadRequest(ctx, err.Error())
		}
		return
	}

	result, err := h.listPort.Execute(ctx, req)
	if err != nil {
		response.InternalError(ctx, err.Error())
		return
	}

	response.OK(ctx, result)
}

// Update handles PUT /api/v1/notifications/:id
func (h *NotificationHandler) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(ctx, "invalid notification ID")
		return
	}

	var body struct {
		Title   *string `json:"title"`
		Message *string `json:"message"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		response.BadRequest(ctx, "invalid request body")
		return
	}

	req := inbound.UpdateNotificationRequest{
		ID:      id,
		Title:   body.Title,
		Message: body.Message,
	}

	if err := validation.ValidateStruct(req); err != nil {
		if validationErr, ok := err.(validation.Errors); ok {
			response.ValidationError(ctx, "validation failed", validationErr.Errors)
		} else {
			response.BadRequest(ctx, err.Error())
		}
		return
	}

	result, err := h.updatePort.Execute(ctx, req)
	if err != nil {
		if err.Error() == "notification not found" {
			response.NotFound(ctx, "notification")
		} else {
			response.BadRequest(ctx, err.Error())
		}
		return
	}

	response.OK(ctx, result.Notification)
}

// Delete handles DELETE /api/v1/notifications/:id
func (h *NotificationHandler) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(ctx, "invalid notification ID")
		return
	}

	req := inbound.DeleteNotificationRequest{ID: id}
	if err := validation.ValidateStruct(req); err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	result, err := h.deletePort.Execute(ctx, req)
	if err != nil {
		if err.Error() == "notification not found" {
			response.NotFound(ctx, "notification")
		} else {
			response.InternalError(ctx, err.Error())
		}
		return
	}

	response.OK(ctx, result)
}