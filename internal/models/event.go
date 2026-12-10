package models

import "time"

// Các loại sự kiện về người dùng
const (
	EventUserCreated = "user.created"
	EventUserUpdated = "user.updated"
	EventUserDeleted = "user.deleted"
)

// UserEvent là tin nhắn gửi qua message broker mỗi khi dữ liệu người dùng thay đổi.
// Khi gửi qua RabbitMQ, struct này được chuyển thành JSON.
type UserEvent struct {
	Type     string    `json:"type"`
	UserUUID string    `json:"user_uuid"`
	Email    string    `json:"email"`
	Time     time.Time `json:"time"`
}
