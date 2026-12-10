package broker

import (
	"context"
	"errors"
	"lesson5/internal/models"
)

// MemoryBroker là hàng đợi đơn giản chạy ngay trong chương trình, dùng channel của Go.
// Dùng khi không có RabbitMQ (chạy thử ở máy cá nhân, viết test).
type MemoryBroker struct {
	events chan models.UserEvent
}

func NewMemoryBroker() Broker {
	// Channel có bộ đệm 100 phần tử: Publish không phải chờ worker đọc xong
	return &MemoryBroker{events: make(chan models.UserEvent, 100)}
}

func (b *MemoryBroker) Publish(ctx context.Context, event models.UserEvent) error {
	select {
	case b.events <- event: // gửi sự kiện vào channel
		return nil
	default: // bộ đệm đã đầy: báo lỗi ngay thay vì bắt request phải chờ
		return errors.New("hàng đợi sự kiện đã đầy")
	}
}

func (b *MemoryBroker) Consume(ctx context.Context, handle func(models.UserEvent)) error {
	for {
		select {
		case event := <-b.events: // nhận sự kiện từ channel
			handle(event)
		case <-ctx.Done(): // server đang tắt
			return nil
		}
	}
}

func (b *MemoryBroker) Close() error {
	return nil
}
