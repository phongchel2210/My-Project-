package repository

import (
	"context"
	"lesson5/internal/models"
	"sync"
)

// InMemoryUserRepository lưu người dùng trong RAM, nên dữ liệu mất khi tắt server.
// Dùng khi chạy thử ở máy cá nhân không có PostgreSQL, và dùng trong unit test.
type InMemoryUserRepository struct {
	// Nhiều request được xử lý đồng thời trên nhiều goroutine,
	// nên cần khóa để không có hai goroutine cùng sửa slice một lúc.
	mu    sync.RWMutex
	users []models.User
}

func NewInMemoryUserRepository() UserRepository {
	return &InMemoryUserRepository{
		users: make([]models.User, 0),
	}
}

func (r *InMemoryUserRepository) FindAll(ctx context.Context) ([]models.User, error) {
	r.mu.RLock() // khóa đọc: nhiều goroutine được đọc cùng lúc
	defer r.mu.RUnlock()

	// Trả về bản sao để code bên ngoài không sửa được slice gốc
	result := make([]models.User, len(r.users))
	copy(result, r.users)
	return result, nil
}

func (r *InMemoryUserRepository) FindByUUID(ctx context.Context, uuid string) (models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.users {
		if user.UUID == uuid {
			return user, nil
		}
	}
	return models.User{}, ErrUserNotFound
}

func (r *InMemoryUserRepository) Create(ctx context.Context, user models.User) error {
	r.mu.Lock() // khóa ghi: chỉ một goroutine được ghi
	defer r.mu.Unlock()

	if r.emailTaken(user.Email, "") {
		return ErrEmailExists
	}
	r.users = append(r.users, user)
	return nil
}

func (r *InMemoryUserRepository) Update(ctx context.Context, user models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.emailTaken(user.Email, user.UUID) {
		return ErrEmailExists
	}
	for i := range r.users {
		if r.users[i].UUID == user.UUID {
			r.users[i] = user
			return nil
		}
	}
	return ErrUserNotFound
}

func (r *InMemoryUserRepository) Delete(ctx context.Context, uuid string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, user := range r.users {
		if user.UUID == uuid {
			r.users = append(r.users[:i], r.users[i+1:]...)
			return nil
		}
	}
	return ErrUserNotFound
}

// emailTaken kiểm tra email đã thuộc về người dùng khác chưa (bỏ qua người có exceptUUID).
// Chỉ gọi hàm này khi đang giữ khóa.
func (r *InMemoryUserRepository) emailTaken(email, exceptUUID string) bool {
	for _, user := range r.users {
		if user.Email == email && user.UUID != exceptUUID {
			return true
		}
	}
	return false
}
