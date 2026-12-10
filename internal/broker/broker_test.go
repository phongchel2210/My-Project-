package broker

import (
	"context"
	"lesson5/internal/models"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func newTestEvent() models.UserEvent {
	return models.UserEvent{
		Type:     models.EventUserCreated,
		UserUUID: uuid.New().String(),
		Email:    "test@example.com",
		Time:     time.Now().UTC().Truncate(time.Second),
	}
}

// checkPublishAndConsume gửi một sự kiện rồi kiểm tra goroutine Consume nhận lại đúng sự kiện đó.
func checkPublishAndConsume(t *testing.T, b Broker) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	want := newTestEvent()
	received := make(chan models.UserEvent, 1)
	consumerDone := make(chan struct{})

	go func() {
		defer close(consumerDone)
		b.Consume(ctx, func(event models.UserEvent) {
			if event.UserUUID == want.UserUUID {
				received <- event
			}
		})
	}()

	if err := b.Publish(ctx, want); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	select {
	case got := <-received:
		if got != want {
			t.Errorf("nhận sai sự kiện:\nmuốn  %+v\nnhận  %+v", want, got)
		}
	case <-ctx.Done():
		t.Fatal("không nhận được sự kiện sau 10 giây")
	}

	// Sau khi hủy ctx, goroutine Consume phải dừng lại
	cancel()
	select {
	case <-consumerDone:
	case <-time.After(5 * time.Second):
		t.Fatal("Consume không dừng sau khi hủy context")
	}
}

func TestMemoryBroker(t *testing.T) {
	checkPublishAndConsume(t, NewMemoryBroker())
}

func TestMemoryBroker_FullQueueReturnsError(t *testing.T) {
	b := NewMemoryBroker()
	ctx := context.Background()

	// Không có ai đọc nên sau 100 tin, bộ đệm đầy
	for i := 0; i < 100; i++ {
		if err := b.Publish(ctx, newTestEvent()); err != nil {
			t.Fatalf("tin thứ %d không được lỗi: %v", i+1, err)
		}
	}
	if err := b.Publish(ctx, newTestEvent()); err == nil {
		t.Fatal("hàng đợi đầy thì Publish phải trả lỗi ngay")
	}
}

// Test này cần RabbitMQ thật, nên chỉ chạy khi có biến môi trường TEST_RABBITMQ_URL.
// Test dùng queue riêng, nên vẫn chạy đúng khi app trong docker compose đang nhận tin từ queue chính.
func TestRabbitMQBroker(t *testing.T) {
	url := os.Getenv("TEST_RABBITMQ_URL")
	if url == "" {
		t.Skip("bỏ qua: chưa đặt TEST_RABBITMQ_URL")
	}

	b, err := NewRabbitMQBroker(url, UserEventsQueue+"_test")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()

	checkPublishAndConsume(t, b)
}
