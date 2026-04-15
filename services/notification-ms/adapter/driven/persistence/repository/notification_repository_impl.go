// Package repository contains the GORM implementation of notification repository.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driven/persistence/mapper"
	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driven/persistence/model"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/entity"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/port/outbound"
	"gorm.io/gorm"
)

// NotificationRepositoryImpl implements outbound.NotificationRepository using GORM.
type NotificationRepositoryImpl struct {
	db *gorm.DB
}

// NewNotificationRepository creates a new GORM notification repository.
func NewNotificationRepository(db *gorm.DB) outbound.NotificationRepository {
	return &NotificationRepositoryImpl{db: db}
}

// Create persists a new notification.
func (r *NotificationRepositoryImpl) Create(ctx context.Context, notification *entity.Notification) error {
	m := mapper.ToModel(notification)
	result := r.db.WithContext(ctx).Create(&m)
	return result.Error
}

// GetByID retrieves a notification by its ID.
func (r *NotificationRepositoryImpl) GetByID(ctx context.Context, id uuid.UUID) (*entity.Notification, error) {
	var m model.NotificationModel
	result := r.db.WithContext(ctx).First(&m, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return mapper.ToDomain(m)
}

// List retrieves notifications with optional filtering and pagination.
func (r *NotificationRepositoryImpl) List(ctx context.Context, filter outbound.ListFilter) (*outbound.ListResult, error) {
	query := r.db.WithContext(ctx).Model(&model.NotificationModel{})

	// Apply filters
	if filter.RecipientID != "" {
		query = query.Where("recipient_id = ?", filter.RecipientID)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	// Get total count
	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (filter.Page - 1) * filter.PageSize
	if offset < 0 {
		offset = 0
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	var models []model.NotificationModel
	result := query.Order("created_at DESC").Offset(offset).Limit(filter.PageSize).Find(&models)
	if result.Error != nil {
		return nil, result.Error
	}

	entities, err := mapper.ToDomainList(models)
	if err != nil {
		return nil, err
	}

	return &outbound.ListResult{
		Notifications: entities,
		TotalCount:    totalCount,
	}, nil
}

// Update updates an existing notification.
func (r *NotificationRepositoryImpl) Update(ctx context.Context, notification *entity.Notification) error {
	m := mapper.ToModel(notification)
	result := r.db.WithContext(ctx).Model(&model.NotificationModel{}).
		Where("id = ?", m.ID).
		Updates(map[string]interface{}{
			"title":      m.Title,
			"message":    m.Message,
			"status":     m.Status,
			"updated_at": m.UpdatedAt,
		})
	return result.Error
}

// Delete removes a notification by its ID.
func (r *NotificationRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.NotificationModel{}, "id = ?", id)
	return result.Error
}