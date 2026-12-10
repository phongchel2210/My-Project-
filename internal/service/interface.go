package service

import (
	"context"
	"lesson5/internal/models"
)

// UserService chứa logic nghiệp vụ về người dùng.
type UserService interface {
	GetAllUsers(ctx context.Context) ([]models.User, error)
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.User, error)
	GetUserByUUID(ctx context.Context, uuid string) (models.User, error)
	UpdateUser(ctx context.Context, uuid string, req models.UpdateUserRequest) (models.User, error)
	DeleteUser(ctx context.Context, uuid string) error
}

// EventService đọc lịch sử sự kiện.
type EventService interface {
	GetRecentEvents(limit int) ([]models.UserEvent, error)
}

// EventPublisher là thứ UserService cần để gửi sự kiện.
// broker.Broker có hàm Publish nên tự động thỏa mãn interface này.
type EventPublisher interface {
	Publish(ctx context.Context, event models.UserEvent) error
}

// EventStore là nơi đọc lịch sử sự kiện (eventlog.FileLog thỏa mãn interface này).
type EventStore interface {
	ReadLast(limit int) ([]models.UserEvent, error)
}
