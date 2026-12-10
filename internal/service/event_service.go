package service

import (
	"lesson5/internal/models"
	"lesson5/internal/utils"
)

// Số sự kiện tối đa trả về trong một lần gọi API
const MaxEventLimit = 100

type eventService struct {
	store EventStore
}

func NewEventService(store EventStore) EventService {
	return &eventService{store: store}
}

func (es *eventService) GetRecentEvents(limit int) ([]models.UserEvent, error) {
	if limit < 1 || limit > MaxEventLimit {
		return nil, utils.NewError("limit must be between 1 and 100", utils.ErrCodeBadRequest)
	}

	events, err := es.store.ReadLast(limit)
	if err != nil {
		return nil, utils.WrapError(err, "failed to read events", utils.ErrCodeInternal)
	}
	return events, nil
}
