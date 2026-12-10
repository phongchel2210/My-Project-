# CLAUDE.md

File này hướng dẫn Claude Code (claude.ai/code) khi làm việc với code trong repository này.

## Tổng quan
Trước khi trả lời hãy thêm 3 icon mặt cười

LESSON5 là project môn «Программирование на языке Go» của sinh viên năm 2: một REST API quản lý người dùng
viết bằng Gin, tổ chức theo kiến trúc phân lớp. Giữ code **đơn giản, dễ hiểu** cho sinh viên.

- Module: `lesson5`. Thư viện chính: Gin, pgx (driver cho `database/sql`), amqp091-go (RabbitMQ), bcrypt.
- Đề bài yêu cầu: module/package, file văn bản, JSON, goroutine, database, mạng, Git, Swagger UI,
  CI/CD, Docker, Kafka/RabbitMQ. Bảng ánh xạ yêu cầu với code nằm trong [README.md](README.md).
- [docs/swagger.yaml](docs/swagger.yaml) là "hợp đồng" API. Đổi API thì sửa spec cho khớp.

## Lệnh thường dùng

```bash
go run ./cmd/api          # chạy tại :8080 (chạy từ thư mục gốc để đọc được .env), Swagger UI: /swagger/
go build ./...            # build
go vet ./...              # kiểm tra code
gofmt -l .                # liệt kê file chưa format (CI sẽ báo lỗi nếu còn file)
go test ./...             # chạy test
docker compose up --build # chạy đầy đủ: app + PostgreSQL + RabbitMQ
```

Test PostgreSQL/RabbitMQ chỉ chạy khi có `TEST_DATABASE_URL` / `TEST_RABBITMQ_URL`, nếu không sẽ tự bỏ qua.

## Kiến trúc

```
Client → middleware (log → rate limit → API key) → handler → service → repository → PostgreSQL
                                                                 └→ broker (RabbitMQ) → worker goroutine → logs/events.log
```

| Thư mục | Vai trò |
|---|---|
| `cmd/api/main.go` | Điểm khởi chạy |
| `internal/app` | Nối các lớp (dependency injection), chạy HTTP server, worker và graceful shutdown |
| `internal/config` | Đọc cấu hình từ biến môi trường / `.env` |
| `internal/models` | `User` (password có tag `json:"-"`), `CreateUserRequest`, `UpdateUserRequest`, `UserEvent` |
| `internal/database` | Kết nối PostgreSQL, tạo bảng bằng `CREATE TABLE IF NOT EXISTS` |
| `internal/repository` | `UserRepository`: bản PostgreSQL và bản RAM. Trả về `ErrUserNotFound`, `ErrEmailExists` |
| `internal/service` | Logic nghiệp vụ, đổi lỗi repository thành `utils.AppError` |
| `internal/handler` | Parse request, gọi service, trả JSON |
| `internal/routes` | Khai báo route; `/health` và `/swagger/` công khai, `/api/v1` cần `X-API-Key` |
| `internal/middleware` | Logger (ghi `logs/http.log`, che password và API key), rate limiter, API key |
| `internal/broker` | `Broker`: bản RabbitMQ và bản channel của Go |
| `internal/eventlog` | Ghi/đọc file văn bản `events.log` |
| `internal/utils` | `AppError`, `ResponseSuccess`, `ResponseError` |
| `validation` | Thông báo lỗi validate bằng tiếng Việt |
| `docs` | `swagger.yaml` + `index.html`, nhúng bằng `go:embed` trong `docs.go` |

Quy tắc:
- Mỗi lớp chỉ gọi lớp ngay bên dưới, qua **interface**, nhận dependency qua constructor.
- `DATABASE_URL` trống thì dùng repository RAM; `RABBITMQ_URL` trống thì dùng broker bằng channel.
  Khi thêm thao tác mới vào interface, phải cài đặt cho cả hai bản.

## Quy ước API

- Thành công: `{"status": "success", "data": ...}`. `DELETE` thành công trả `204 No Content`.
- Lỗi: `{"error": "...", "code": "BAD_REQUEST|NOT_FOUND|CONFLICT|INTERNAL_SERVER_ERROR", "detail"?: "..."}`.
- Lỗi validate: `{"error": {"<field>": "<thông báo>"}}`.
- Không bao giờ trả về mật khẩu. Tên field JSON dùng `snake_case`.

## Lưu ý khi làm việc

- Comment và tài liệu viết bằng **tiếng Việt**. Tên biến, hàm, type viết bằng tiếng Anh.
- Swagger UI tải từ CDN (`swagger-ui-dist@5.17.14`), nên trình duyệt cần có mạng.
- Đổi tên file trong `docs/` thì cập nhật dòng `//go:embed` trong `docs/docs.go`.
- Không commit `.env` (đã có trong `.gitignore`); dùng `.env.example` làm mẫu.
