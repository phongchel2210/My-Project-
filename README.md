# LESSON5: REST API quản lý người dùng bằng Go

Project cho môn «Программирование на языке Go» (проектная работа).
Ứng dụng là một REST API quản lý người dùng (CRUD), lưu dữ liệu trong PostgreSQL,
gửi sự kiện qua RabbitMQ và có tài liệu Swagger UI.

> Mới đọc code lần đầu? Xem [GIAI_THICH_CODE.md](GIAI_THICH_CODE.md) để hiểu sơ bộ từng file.

## Đáp ứng yêu cầu của đề bài

| Yêu cầu | Làm ở đâu |
|---|---|
| Модули и пакеты | Module `lesson5` trong `go.mod`. Code chia thành nhiều package trong `internal/` |
| Работа с текстовыми файлами | `internal/eventlog/file_log.go` ghi và đọc file `logs/events.log` từng dòng (`os.OpenFile`, `bufio.Scanner`). Log HTTP ghi vào `logs/http.log` |
| Работа с JSON | Struct tag `json` và `binding` trong `internal/models`. Sự kiện được chuyển thành JSON trước khi gửi RabbitMQ (`internal/broker/rabbitmq.go`) |
| Параллелизм | Goroutine, channel, `sync.WaitGroup`, `sync.Mutex`, `context`: worker nhận sự kiện và graceful shutdown trong `internal/app/app.go`, hàng đợi bằng channel trong `internal/broker/memory.go`, khóa trong repository và rate limiter |
| Работа с базой данных | PostgreSQL qua thư viện chuẩn `database/sql`: `internal/database/postgres.go`, `internal/repository/postgres_user_repository.go` |
| Сетевое программирование | HTTP server (Gin trên `net/http`), kết nối TCP tới PostgreSQL và RabbitMQ |
| Git | `.gitignore` và quy trình làm việc nhóm ở cuối file này |
| Swagger UI | `docs/swagger.yaml`, xem tại http://localhost:8080/swagger/ |
| CI/CD | `.github/workflows/ci-cd.yml` |
| Docker | `Dockerfile`, `docker-compose.yml` |
| Kafka/RabbitMQ | RabbitMQ: `internal/broker/rabbitmq.go` |
| Тестирование (điểm cộng) | Các file `*_test.go`, chạy bằng `go test ./...` |
| Паттерны проектирования (điểm cộng) | Repository, Dependency Injection qua constructor, Strategy (đổi PostgreSQL/RAM và RabbitMQ/channel nhờ interface), Middleware chain, Publisher/Subscriber |

## Kiến trúc

```
Client ──HTTP──> middleware ──> handler ──> service ──> repository ──> PostgreSQL
                 (log, rate limit,             │
                  API key)                     │ gửi sự kiện (JSON)
                                               ▼
                                           RabbitMQ ──> worker (goroutine) ──> logs/events.log
```

- **handler**: đọc request, kiểm tra dữ liệu, trả JSON và HTTP status.
- **service**: logic nghiệp vụ: chuẩn hóa email, băm mật khẩu bằng bcrypt, gửi sự kiện.
- **repository**: đọc/ghi database. Có 2 bản: PostgreSQL và RAM (dùng khi chạy thử và khi test).
- **broker**: gửi/nhận sự kiện. Có 2 bản: RabbitMQ và channel của Go.
- **worker**: goroutine chạy nền, nhận sự kiện từ broker rồi ghi vào file văn bản.

Mỗi lớp chỉ gọi lớp ngay dưới nó qua interface. Các phần được nối với nhau trong `internal/app`.

## Chạy project

### Cách 1: chạy nhanh, không cần Docker

```bash
cp .env.example .env   # lần đầu
go run ./cmd/api
```

Khi `DATABASE_URL` và `RABBITMQ_URL` để trống, dữ liệu lưu trong RAM và hàng đợi dùng channel của Go.
Mở Swagger UI tại http://localhost:8080/swagger/, bấm **Authorize** và nhập API key.

> Chạy lệnh từ thư mục gốc project để chương trình tìm thấy file `.env`.

### Cách 2: chạy đầy đủ bằng Docker Compose

```bash
docker compose up --build
```

| Dịch vụ | Địa chỉ |
|---|---|
| API và Swagger UI | http://localhost:8080/swagger/ |
| Trang quản trị RabbitMQ | http://localhost:15672 (guest / guest) |
| PostgreSQL | localhost:5432 (postgres / postgres, database `lesson5`) |

Tắt hệ thống: `docker compose down`. Thêm `-v` nếu muốn xóa luôn dữ liệu.

### Cách 3: chạy code Go ở máy, PostgreSQL và RabbitMQ trong Docker

```bash
docker compose up -d postgres rabbitmq
```

Sau đó mở file `.env`, điền `DATABASE_URL` và `RABBITMQ_URL` theo mẫu trong `.env.example`, rồi chạy `go run ./cmd/api`.

## Cấu hình

| Biến môi trường | Mặc định | Ý nghĩa |
|---|---|---|
| `PORT` | `8080` | Cổng HTTP |
| `API_KEY` | `secret-key` | Khóa client phải gửi trong header `X-API-Key` |
| `DATABASE_URL` | trống | Chuỗi kết nối PostgreSQL. Trống thì lưu trong RAM |
| `RABBITMQ_URL` | trống | Địa chỉ RabbitMQ. Trống thì dùng channel của Go |
| `LOG_DIR` | `logs` | Thư mục chứa `http.log` và `events.log` |

## API

| Method | Đường dẫn | Mô tả |
|---|---|---|
| GET | `/health` | Kiểm tra server, không cần API key |
| GET | `/api/v1/users` | Danh sách người dùng |
| POST | `/api/v1/users` | Tạo người dùng |
| GET | `/api/v1/users/{uuid}` | Xem một người dùng |
| PUT | `/api/v1/users/{uuid}` | Cập nhật người dùng |
| DELETE | `/api/v1/users/{uuid}` | Xóa người dùng, trả về `204` |
| GET | `/api/v1/events?limit=20` | Các sự kiện mới nhất, đọc từ file `events.log` |

Ví dụ gọi bằng Git Bash. Trong PowerShell hãy gõ `curl.exe` thay cho `curl`.

```bash
# Tạo người dùng
curl -X POST http://localhost:8080/api/v1/users \
  -H "X-API-Key: secret-key" -H "Content-Type: application/json" \
  -d '{"name":"Nguyen Van A","email":"a@example.com","age":20,"password":"matkhau123","status":1,"level":1}'

# Xem danh sách
curl -H "X-API-Key: secret-key" http://localhost:8080/api/v1/users

# Xem các sự kiện đã ghi vào file
curl -H "X-API-Key: secret-key" http://localhost:8080/api/v1/events
```

## Test

```bash
go test ./...          # chạy toàn bộ test
go test -v ./...       # hiện tên từng test
go test -race ./...    # kiểm tra race condition (cần cài gcc, CI luôn chạy chế độ này)
```

Test cho PostgreSQL và RabbitMQ chỉ chạy khi có biến môi trường `TEST_DATABASE_URL` và `TEST_RABBITMQ_URL`.
Nếu không có, các test này tự bỏ qua. Trên CI, hai biến này luôn được đặt.

```bash
docker compose up -d postgres rabbitmq
export TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/lesson5?sslmode=disable"
export TEST_RABBITMQ_URL="amqp://guest:guest@localhost:5672/"
go test ./...
```

## CI/CD

File `.github/workflows/ci-cd.yml` chạy trên GitHub Actions:

1. **Job `test`** chạy ở mọi lần push và Pull Request. Job kiểm tra `gofmt`, chạy `go vet`,
   chạy toàn bộ test với PostgreSQL và RabbitMQ thật, rồi build chương trình.
2. **Job `docker`** chỉ chạy khi push lên `main` hoặc `master` và job `test` đã thành công.
   Job build Docker image và đẩy lên GitHub Container Registry: `ghcr.io/<tên-tài-khoản>/<tên-repo>`.

Để triển khai lên server, cài Docker trên server rồi kéo image mới nhất về:

```bash
docker pull ghcr.io/<tên-tài-khoản>/<tên-repo>:latest
```

## Làm việc nhóm với Git

Quy ước: nhánh `main` luôn chạy được. Mỗi người làm trên nhánh riêng rồi gộp vào qua Pull Request.

```bash
git checkout main && git pull                  # lấy code mới nhất
git checkout -b feature/ten-chuc-nang          # tạo nhánh mới
# ... sửa code ...
gofmt -w . && go test ./...                    # kiểm tra trước khi commit
git add . && git commit -m "Thêm chức năng ..."
git push -u origin feature/ten-chuc-nang       # đẩy lên rồi mở Pull Request trên GitHub
```

Pull Request chỉ được merge khi CI chạy thành công và có một bạn khác review.

## Cấu trúc thư mục

```
cmd/api/main.go          Điểm khởi chạy chương trình
docs/                    swagger.yaml + index.html (Swagger UI), nhúng vào binary bằng go:embed
internal/app/            Khởi tạo và nối các thành phần, chạy server, graceful shutdown
internal/config/         Đọc cấu hình từ biến môi trường
internal/models/         Struct dữ liệu: User, request, UserEvent
internal/database/       Kết nối PostgreSQL và tạo bảng
internal/repository/     Lưu trữ người dùng: PostgreSQL và RAM
internal/service/        Logic nghiệp vụ
internal/handler/        Xử lý HTTP request
internal/routes/         Khai báo đường dẫn và middleware
internal/middleware/     Ghi log, giới hạn tốc độ, kiểm tra API key
internal/broker/         Gửi/nhận sự kiện: RabbitMQ và channel của Go
internal/eventlog/       Đọc/ghi file văn bản events.log
internal/utils/          Lỗi dùng chung và hàm tiện ích
validation/              Thông báo lỗi kiểm tra dữ liệu bằng tiếng Việt
```
