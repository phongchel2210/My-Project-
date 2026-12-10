package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// Đăng ký driver "pgx" cho database/sql (dấu _ nghĩa là chỉ cần chạy hàm init của package)
	_ "github.com/jackc/pgx/v5/stdlib"
)

// schema tạo bảng users nếu chưa có. Chạy mỗi lần khởi động nên phải dùng IF NOT EXISTS.
const schema = `
CREATE TABLE IF NOT EXISTS users (
    uuid       UUID PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    email      VARCHAR(255) NOT NULL UNIQUE,
    age        INT          NOT NULL,
    password   VARCHAR(255) NOT NULL,
    status     INT          NOT NULL,
    level      INT          NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);`

// Connect mở kết nối tới PostgreSQL, kiểm tra kết nối và tạo bảng nếu chưa có.
func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}

	// Không chờ quá 10 giây cho bước khởi tạo
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("không kết nối được PostgreSQL: %w", err)
	}

	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("tạo bảng users thất bại: %w", err)
	}
	return db, nil
}
