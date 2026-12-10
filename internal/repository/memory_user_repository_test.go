package repository

import (
	"context"
	"errors"
	"fmt"
	"lesson5/internal/models"
	"sync"
	"sync/atomic"
	"testing"
)

// 100 goroutine cùng thêm người dùng một lúc: không được mất dữ liệu.
// Chạy với "go test -race" để Go phát hiện lỗi truy cập dữ liệu đồng thời.
func TestInMemoryRepository_ConcurrentCreate(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			user := models.User{UUID: fmt.Sprint(i), Email: fmt.Sprintf("user%d@example.com", i)}
			if err := repo.Create(ctx, user); err != nil {
				t.Errorf("tạo người dùng %d lỗi: %v", i, err)
			}
		}()
	}
	wg.Wait()

	users, _ := repo.FindAll(ctx)
	if len(users) != 100 {
		t.Fatalf("muốn 100 người dùng, nhận được %d", len(users))
	}
}

// 50 goroutine cùng đăng ký một email: chỉ đúng 1 goroutine được thành công.
func TestInMemoryRepository_ConcurrentSameEmail(t *testing.T) {
	repo := NewInMemoryUserRepository()
	ctx := context.Background()

	var success atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := repo.Create(ctx, models.User{UUID: fmt.Sprint(i), Email: "same@example.com"})
			if err == nil {
				success.Add(1)
			} else if !errors.Is(err, ErrEmailExists) {
				t.Errorf("lỗi không mong muốn: %v", err)
			}
		}()
	}
	wg.Wait()

	if success.Load() != 1 {
		t.Fatalf("chỉ 1 goroutine được tạo thành công, thực tế có %d", success.Load())
	}
}
