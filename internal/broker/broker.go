package broker

import (
	"context"
	"lesson5/internal/models"
)

// UserEventsQueue là tên hàng đợi (queue) chứa các sự kiện về người dùng.
const UserEventsQueue = "user_events"

// Broker gửi và nhận sự kiện qua hàng đợi tin nhắn.
// Có 2 cách cài đặt: RabbitMQ (RabbitMQBroker) và channel của Go (MemoryBroker).
type Broker interface {
	// Publish gửi một sự kiện vào hàng đợi.
	Publish(ctx context.Context, event models.UserEvent) error

	// Consume nhận từng sự kiện trong hàng đợi và gọi hàm handle để xử lý.
	// Hàm này chạy mãi cho tới khi ctx bị hủy, nên phải gọi trong một goroutine riêng.
	Consume(ctx context.Context, handle func(models.UserEvent)) error

	// Close đóng kết nối tới broker.
	Close() error
}
