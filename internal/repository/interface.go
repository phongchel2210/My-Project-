package repository

import (
	"context"
	"errors"
	"lesson5/internal/models"
)

// Các lỗi chung mà mọi repository đều trả về, để service xử lý giống nhau.
var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailExists  = errors.New("email already exists")
)

// UserRepository gồm các thao tác đọc/ghi dữ liệu người dùng.
// Có 2 cách cài đặt: lưu trong RAM (InMemoryUserRepository)
// và lưu trong PostgreSQL (PostgresUserRepository).
type UserRepository interface {
	FindAll(ctx context.Context) ([]models.User, error)
	FindByUUID(ctx context.Context, uuid string) (models.User, error)
	Create(ctx context.Context, user models.User) error
	Update(ctx context.Context, user models.User) error
	Delete(ctx context.Context, uuid string) error
}
