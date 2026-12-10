package repository

import (
	"context"
	"errors"
	"lesson5/internal/database"
	"lesson5/internal/models"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Test này cần PostgreSQL thật, nên chỉ chạy khi có biến môi trường TEST_DATABASE_URL.
// Trên CI (GitHub Actions) biến này được đặt sẵn. Ở máy cá nhân có thể chạy:
//
//	docker compose up -d postgres
//	TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/lesson5?sslmode=disable" go test ./internal/repository/
func TestPostgresUserRepository(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("bỏ qua: chưa đặt TEST_DATABASE_URL")
	}

	db, err := database.Connect(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)
	ctx := context.Background()

	// PostgreSQL lưu thời gian chính xác tới micro giây
	now := time.Now().UTC().Truncate(time.Microsecond)
	user := models.User{
		UUID:      uuid.New().String(),
		Name:      "Test User",
		Email:     uuid.New().String() + "@example.com", // email ngẫu nhiên để không trùng giữa các lần chạy
		Age:       20,
		Password:  "hashed-password",
		Status:    1,
		Level:     1,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Tạo
	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { repo.Delete(context.Background(), user.UUID) })

	// Tìm theo UUID
	got, err := repo.FindByUUID(ctx, user.UUID)
	if err != nil {
		t.Fatalf("FindByUUID: %v", err)
	}
	if got.Email != user.Email || got.Name != user.Name || got.Password != user.Password || !got.CreatedAt.Equal(user.CreatedAt) {
		t.Errorf("đọc lại không giống lúc ghi:\nmuốn  %+v\nnhận  %+v", user, got)
	}

	// Trùng email
	duplicate := user
	duplicate.UUID = uuid.New().String()
	if err := repo.Create(ctx, duplicate); !errors.Is(err, ErrEmailExists) {
		t.Errorf("trùng email: muốn ErrEmailExists, nhận được %v", err)
	}

	// Danh sách phải chứa người dùng vừa tạo
	users, err := repo.FindAll(ctx)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	found := false
	for _, u := range users {
		if u.UUID == user.UUID {
			found = true
		}
	}
	if !found {
		t.Error("FindAll không có người dùng vừa tạo")
	}

	// Cập nhật
	user.Name = "Updated Name"
	user.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
	if err := repo.Update(ctx, user); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, _ = repo.FindByUUID(ctx, user.UUID)
	if got.Name != "Updated Name" {
		t.Errorf("tên chưa được cập nhật: %q", got.Name)
	}

	// Cập nhật người không tồn tại
	ghost := user
	ghost.UUID = uuid.New().String()
	ghost.Email = uuid.New().String() + "@example.com"
	if err := repo.Update(ctx, ghost); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("cập nhật người không tồn tại: muốn ErrUserNotFound, nhận được %v", err)
	}

	// Xóa
	if err := repo.Delete(ctx, user.UUID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.FindByUUID(ctx, user.UUID); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("sau khi xóa: muốn ErrUserNotFound, nhận được %v", err)
	}
	if err := repo.Delete(ctx, user.UUID); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("xóa lần hai: muốn ErrUserNotFound, nhận được %v", err)
	}
}
