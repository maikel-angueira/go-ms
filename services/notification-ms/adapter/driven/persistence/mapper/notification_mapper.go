// Package mapper contains mapping functions between domain entities and GORM models.
package mapper

import (
	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driven/persistence/model"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/entity"
	"github.com/maikel.angueira/go-ms/services/notification-ms/core/domain/valueobject"
)

// ToDomain converts a GORM model to a domain entity.
func ToDomain(m model.NotificationModel) (*entity.Notification, error) {
	nType, err := valueobject.NewNotificationType(m.Type)
	if err != nil {
		return nil, err
	}

	status, err := valueobject.NewNotificationStatus(m.Status)
	if err != nil {
		return nil, err
	}

	return entity.Reconstitute(
		m.ID,
		m.Title,
		m.Message,
		nType,
		status,
		m.RecipientID,
		m.CreatedAt,
		m.UpdatedAt,
	), nil
}

// ToModel converts a domain entity to a GORM model.
func ToModel(e *entity.Notification) model.NotificationModel {
	return model.NotificationModel{
		ID:          e.ID(),
		Title:       e.Title(),
		Message:     e.Message(),
		Type:        e.Type().String(),
		Status:      e.Status().String(),
		RecipientID: e.RecipientID(),
		CreatedAt:   e.CreatedAt(),
		UpdatedAt:   e.UpdatedAt(),
	}
}

// ToDomainList converts a list of GORM models to domain entities.
func ToDomainList(models []model.NotificationModel) ([]*entity.Notification, error) {
	entities := make([]*entity.Notification, 0, len(models))
	for _, m := range models {
		e, err := ToDomain(m)
		if err != nil {
			return nil, err
		}
		entities = append(entities, e)
	}
	return entities, nil
}