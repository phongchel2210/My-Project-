package models

import "time"

// User là dữ liệu người dùng được lưu trong database và trả về cho client.
type User struct {
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int       `json:"age"`
	Password  string    `json:"-"` // dấu "-": không bao giờ đưa mật khẩu vào JSON
	Status    int       `json:"status"`
	Level     int       `json:"level"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserRequest là body JSON khi tạo người dùng (POST /api/v1/users).
// Tag binding dùng để Gin tự kiểm tra dữ liệu đầu vào.
type CreateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Age      int    `json:"age" binding:"required,gt=18"`
	Password string `json:"password" binding:"required,min=8"`
	Status   int    `json:"status" binding:"required,oneof=1 2"`
	Level    int    `json:"level" binding:"required,oneof=1 2"`
}

// UpdateUserRequest là body JSON khi cập nhật người dùng (PUT /api/v1/users/{uuid}).
// Mật khẩu không bắt buộc: để trống thì giữ nguyên mật khẩu cũ.
type UpdateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Age      int    `json:"age" binding:"required,gt=18"`
	Password string `json:"password" binding:"omitempty,min=8"`
	Status   int    `json:"status" binding:"required,oneof=1 2"`
	Level    int    `json:"level" binding:"required,oneof=1 2"`
}
