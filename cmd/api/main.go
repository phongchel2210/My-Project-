package main

import (
	"lesson5/internal/app"
	"lesson5/internal/config"
	"log"
)

func main() {
	// Đọc cấu hình từ biến môi trường (và file .env nếu có)
	cfg := config.NewConfig()

	// Khởi tạo ứng dụng: database, message broker, các module
	application, err := app.NewApplication(cfg)
	if err != nil {
		log.Fatalf("Khởi tạo ứng dụng thất bại: %v", err)
	}

	// Chạy server cho tới khi nhận tín hiệu tắt
	if err := application.Run(); err != nil {
		log.Fatalf("Server gặp lỗi: %v", err)
	}
}
