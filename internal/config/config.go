package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config chứa toàn bộ cấu hình của ứng dụng, được đọc từ biến môi trường.
type Config struct {
	ServerAddress string // địa chỉ server lắng nghe, ví dụ ":8080"
	APIKey        string // khóa mà client phải gửi trong header X-API-Key
	DatabaseURL   string // chuỗi kết nối PostgreSQL. Để trống thì lưu dữ liệu trong RAM
	RabbitMQURL   string // địa chỉ RabbitMQ. Để trống thì dùng hàng đợi trong bộ nhớ
	LogDir        string // thư mục chứa các file log
}

// NewConfig đọc file .env (nếu có) rồi lấy cấu hình từ biến môi trường.
func NewConfig() *Config {
	// File .env chỉ dùng khi chạy ở máy cá nhân (chạy lệnh từ thư mục gốc project).
	// Trong Docker, biến môi trường do docker-compose truyền vào.
	if err := godotenv.Load(); err != nil {
		log.Println("Không tìm thấy file .env, dùng biến môi trường của hệ thống")
	}

	return &Config{
		ServerAddress: ":" + getEnv("PORT", "8080"),
		APIKey:        getEnv("API_KEY", "secret-key"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		RabbitMQURL:   os.Getenv("RABBITMQ_URL"),
		LogDir:        getEnv("LOG_DIR", "logs"),
	}
}

// getEnv trả về giá trị biến môi trường, hoặc giá trị mặc định nếu biến đó trống.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
