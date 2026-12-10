package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"lesson5/internal/models"
	"log"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQBroker gửi và nhận sự kiện qua RabbitMQ (giao thức AMQP).
type RabbitMQBroker struct {
	conn  *amqp.Connection
	queue string // tên queue để gửi và nhận tin

	// Channel riêng để gửi tin. Nhiều request có thể gửi cùng lúc nên cần khóa.
	publishMu sync.Mutex
	publishCh *amqp.Channel
}

// NewRabbitMQBroker kết nối tới RabbitMQ và tạo queue nếu chưa có.
// Ứng dụng dùng queue UserEventsQueue, còn test dùng queue riêng để không tranh tin nhắn với app.
func NewRabbitMQBroker(url, queue string) (Broker, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("không kết nối được RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	// durable = true: queue vẫn còn khi RabbitMQ khởi động lại
	if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		conn.Close()
		return nil, err
	}

	return &RabbitMQBroker{conn: conn, queue: queue, publishCh: ch}, nil
}

func (b *RabbitMQBroker) Publish(ctx context.Context, event models.UserEvent) error {
	// Chuyển sự kiện thành JSON để gửi đi
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	b.publishMu.Lock()
	defer b.publishMu.Unlock()

	return b.publishCh.PublishWithContext(ctx,
		"",      // exchange mặc định: gửi thẳng vào queue có tên trùng routing key
		b.queue, // routing key
		false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent, // tin nhắn được lưu xuống đĩa, không mất khi RabbitMQ restart
			Body:         body,
		})
}

func (b *RabbitMQBroker) Consume(ctx context.Context, handle func(models.UserEvent)) error {
	// Dùng channel riêng cho việc nhận tin, tách khỏi channel gửi tin
	ch, err := b.conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	// autoAck = true: RabbitMQ coi tin nhắn là đã xử lý ngay khi gửi cho chúng ta
	deliveries, err := ch.Consume(b.queue, "", true, false, false, false, nil)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-deliveries:
			if !ok {
				return errors.New("RabbitMQ đã đóng kết nối")
			}

			// Đọc JSON trong tin nhắn thành struct UserEvent
			var event models.UserEvent
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				log.Printf("Bỏ qua tin nhắn không đúng định dạng: %v", err)
				continue
			}
			handle(event)
		}
	}
}

func (b *RabbitMQBroker) Close() error {
	return b.conn.Close()
}
