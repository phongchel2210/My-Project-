package service

import (
	"context"
	"errors"
	"lesson5/internal/models"
	"lesson5/internal/repository"
	"lesson5/internal/utils"
	"sync"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// fakePublisher thay cho message broker thật: chỉ ghi nhớ các sự kiện đã nhận.
type fakePublisher struct {
	mu     sync.Mutex
	events []models.UserEvent
}

func (p *fakePublisher) Publish(ctx context.Context, event models.UserEvent) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, event)
	return nil
}

func (p *fakePublisher) eventTypes() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	types := make([]string, len(p.events))
	for i, event := range p.events {
		types[i] = event.Type
	}
	return types
}

func newTestService() (UserService, *fakePublisher) {
	publisher := &fakePublisher{}
	return NewUserService(repository.NewInMemoryUserRepository(), publisher), publisher
}

func newCreateRequest(email string) models.CreateUserRequest {
	return models.CreateUserRequest{
		Name:     "  Nguyen Van A  ",
		Email:    email,
		Age:      20,
		Password: "matkhau123",
		Status:   1,
		Level:    1,
	}
}

// assertErrorCode kiểm tra err là AppError với mã lỗi mong muốn.
func assertErrorCode(t *testing.T, err error, want utils.ErrorCode) {
	t.Helper()
	var appErr *utils.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("muốn AppError mã %s, nhận được: %v", want, err)
	}
	if appErr.Code != want {
		t.Fatalf("muốn mã lỗi %s, nhận được %s", want, appErr.Code)
	}
}

func TestCreateUser_Success(t *testing.T) {
	svc, publisher := newTestService()

	user, err := svc.CreateUser(context.Background(), newCreateRequest("  Test@Example.COM "))
	if err != nil {
		t.Fatalf("không mong có lỗi: %v", err)
	}

	if user.UUID == "" {
		t.Error("UUID phải được tạo tự động")
	}
	if user.Email != "test@example.com" {
		t.Errorf("email phải được chuẩn hóa, nhận được %q", user.Email)
	}
	if user.Name != "Nguyen Van A" {
		t.Errorf("tên phải được bỏ khoảng trắng hai đầu, nhận được %q", user.Name)
	}
	if user.Password == "matkhau123" {
		t.Error("không được lưu mật khẩu gốc")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("matkhau123")); err != nil {
		t.Errorf("mật khẩu băm không khớp: %v", err)
	}
	if got := publisher.eventTypes(); len(got) != 1 || got[0] != models.EventUserCreated {
		t.Errorf("phải gửi đúng 1 sự kiện user.created, nhận được %v", got)
	}
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	if _, err := svc.CreateUser(ctx, newCreateRequest("a@example.com")); err != nil {
		t.Fatalf("lần tạo đầu tiên không được lỗi: %v", err)
	}

	// Cùng email nhưng khác chữ hoa/thường vẫn tính là trùng
	_, err := svc.CreateUser(ctx, newCreateRequest("A@EXAMPLE.com"))
	assertErrorCode(t, err, utils.ErrCodeConflict)
}

func TestGetUserByUUID_NotFound(t *testing.T) {
	svc, _ := newTestService()

	_, err := svc.GetUserByUUID(context.Background(), "3fa85f64-5717-4562-b3fc-2c963f66afa6")
	assertErrorCode(t, err, utils.ErrCodeNotFound)
}

func TestUpdateUser_KeepsPasswordWhenEmpty(t *testing.T) {
	svc, publisher := newTestService()
	ctx := context.Background()
	created, _ := svc.CreateUser(ctx, newCreateRequest("a@example.com"))

	updated, err := svc.UpdateUser(ctx, created.UUID, models.UpdateUserRequest{
		Name: "Nguyen Van B", Email: "b@example.com", Age: 25, Status: 2, Level: 2,
	})
	if err != nil {
		t.Fatalf("không mong có lỗi: %v", err)
	}

	if updated.Name != "Nguyen Van B" || updated.Email != "b@example.com" || updated.Age != 25 {
		t.Errorf("dữ liệu chưa được cập nhật: %+v", updated)
	}
	if updated.Password != created.Password {
		t.Error("không gửi mật khẩu mới thì phải giữ mật khẩu cũ")
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Error("created_at không được thay đổi khi cập nhật")
	}
	if got := publisher.eventTypes(); len(got) != 2 || got[1] != models.EventUserUpdated {
		t.Errorf("phải gửi sự kiện user.updated, nhận được %v", got)
	}
}

func TestUpdateUser_ChangesPassword(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()
	created, _ := svc.CreateUser(ctx, newCreateRequest("a@example.com"))

	updated, err := svc.UpdateUser(ctx, created.UUID, models.UpdateUserRequest{
		Name: "A", Email: "a@example.com", Age: 20, Password: "matkhaumoi456", Status: 1, Level: 1,
	})
	if err != nil {
		t.Fatalf("không mong có lỗi: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(updated.Password), []byte("matkhaumoi456")); err != nil {
		t.Error("mật khẩu mới chưa được lưu")
	}
}

func TestUpdateUser_EmailTakenByOtherUser(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()
	svc.CreateUser(ctx, newCreateRequest("a@example.com"))
	second, _ := svc.CreateUser(ctx, newCreateRequest("b@example.com"))

	_, err := svc.UpdateUser(ctx, second.UUID, models.UpdateUserRequest{
		Name: "B", Email: "a@example.com", Age: 20, Status: 1, Level: 1,
	})
	assertErrorCode(t, err, utils.ErrCodeConflict)
}

func TestDeleteUser(t *testing.T) {
	svc, publisher := newTestService()
	ctx := context.Background()
	created, _ := svc.CreateUser(ctx, newCreateRequest("a@example.com"))

	if err := svc.DeleteUser(ctx, created.UUID); err != nil {
		t.Fatalf("không mong có lỗi: %v", err)
	}

	_, err := svc.GetUserByUUID(ctx, created.UUID)
	assertErrorCode(t, err, utils.ErrCodeNotFound)

	// Xóa lần hai thì báo không tìm thấy
	assertErrorCode(t, svc.DeleteUser(ctx, created.UUID), utils.ErrCodeNotFound)

	if got := publisher.eventTypes(); len(got) != 2 || got[1] != models.EventUserDeleted {
		t.Errorf("phải gửi sự kiện user.deleted, nhận được %v", got)
	}
}
