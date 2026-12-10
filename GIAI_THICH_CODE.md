# Giải thích code project LESSON5

Tài liệu này giúp bạn hiểu sơ bộ từng file trong project: file đó làm gì, dùng kiến thức Go nào.
Nên mở code bên cạnh để đọc kèm. Bấm vào tên file để mở file đó trong VS Code.
Bảng ánh xạ yêu cầu của đề bài với code nằm trong [README.md](README.md).

---

## 1. Bức tranh tổng thể

Chương trình là một REST API quản lý người dùng. Client như Postman hoặc Swagger UI gửi HTTP request,
server xử lý rồi trả về JSON.

Code được chia thành nhiều lớp, mỗi lớp làm một việc:

```
Postman ──HTTP──> middleware ──> handler ──> service ──> repository ──> PostgreSQL
                                                │
                                                └──> broker ──> RabbitMQ ──> worker ──> logs/events.log
```

| Lớp | So sánh đời thường | Việc chính |
|---|---|---|
| middleware | Bảo vệ ở cổng | Kiểm tra API key, chặn gửi quá nhanh, ghi sổ ai ra vào |
| handler | Lễ tân | Nhận yêu cầu, kiểm tra giấy tờ đủ chưa, trả kết quả |
| service | Nhân viên nghiệp vụ | Làm theo quy định: băm mật khẩu, chuẩn hóa email |
| repository | Thủ kho | Cất dữ liệu vào và lấy dữ liệu ra |
| broker và worker | Bưu điện và người ghi sổ | Gửi thông báo đi, người khác nhận và ghi lại |

Lợi ích của việc chia lớp: sửa một lớp không ảnh hưởng tới lớp khác.
Ví dụ, đổi từ lưu trong RAM sang PostgreSQL chỉ cần đổi repository, còn handler và service giữ nguyên.

---

## 2. Đi theo một request: tạo người dùng

Khi bạn gửi `POST /api/v1/users` từ Postman, chương trình chạy qua các bước sau:

1. **Tìm đường đi.** [routes.go](internal/routes/routes.go) thấy đường dẫn `/api/v1/users` ứng với hàm `CreateUser`.
2. **Qua 3 middleware theo thứ tự.** Ghi log, kiểm tra có gửi quá nhanh không, kiểm tra header `X-API-Key`.
   Sai ở bước nào thì request dừng ở đó và nhận lỗi.
3. **Handler đọc dữ liệu.** [user_handler.go](internal/handler/user_handler.go) đọc JSON vào struct `CreateUserRequest`.
   Gin tự kiểm tra các tag `binding`, ví dụ email phải đúng dạng, tuổi phải lớn hơn 18. Sai thì trả lỗi 400.
4. **Service xử lý nghiệp vụ.** [user_service.go](internal/service/user_service.go) băm mật khẩu bằng bcrypt,
   tạo UUID, đổi email thành chữ thường, ghi thời gian tạo.
5. **Repository lưu dữ liệu.** Câu lệnh `INSERT` lưu người dùng vào PostgreSQL.
   Nếu trùng email, PostgreSQL báo lỗi và repository đổi lỗi đó thành `ErrEmailExists`.
6. **Gửi sự kiện.** Service gửi sự kiện `user.created` vào RabbitMQ thông qua broker.
7. **Trả kết quả.** Handler trả mã `201` cùng thông tin người dùng dạng JSON. Mật khẩu không bao giờ có trong JSON.
8. **Worker ghi file.** Cùng lúc đó, ở một goroutine khác, worker nhận sự kiện từ RabbitMQ
   và ghi thêm một dòng vào file `logs/events.log`.

Hiểu được 8 bước này là bạn đã hiểu gần hết project.

---

## 3. Giải thích từng file

### 3.1. Khởi động chương trình

**[cmd/api/main.go](cmd/api/main.go)** là điểm bắt đầu của chương trình. File này chỉ làm ba việc:
đọc cấu hình, tạo ứng dụng, chạy server. Nếu có lỗi thì `log.Fatalf` in lỗi ra rồi thoát.

**[internal/config/config.go](internal/config/config.go)** đọc file `.env` bằng thư viện godotenv,
rồi đọc các biến môi trường vào struct `Config`. Hàm `getEnv` trả về giá trị mặc định khi biến bị trống.
Nhờ dùng biến môi trường, cùng một code chạy được ở máy bạn lẫn trong Docker, chỉ khác cấu hình.

**[internal/app/app.go](internal/app/app.go)** lắp ráp toàn bộ ứng dụng. Đây là file quan trọng nhất về lập trình song song.

- `NewApplication` chọn nơi lưu dữ liệu và message broker:
  có `DATABASE_URL` thì dùng PostgreSQL, không có thì dùng RAM.
  Có `RABBITMQ_URL` thì dùng RabbitMQ, không có thì dùng channel của Go.
  Sau đó hàm tạo các module và đăng ký đường dẫn.
- `Run` chạy 3 goroutine: HTTP server, worker nhận sự kiện, và goroutine dọn dẹp rate limiter.
  Hàm chờ tín hiệu tắt từ Ctrl + C hoặc `docker stop`, rồi tắt từ từ (graceful shutdown):
  ngừng nhận request mới, chờ các request đang chạy xong trong tối đa 10 giây,
  chờ các goroutine dừng bằng `WaitGroup`, cuối cùng đóng kết nối database và RabbitMQ.
- `runEventWorker` nhận từng sự kiện từ broker và ghi vào file.

**[internal/app/user_module.go](internal/app/user_module.go)** và **[event_module.go](internal/app/event_module.go)**
nối các lớp của từng module với nhau: tạo service từ repository, tạo handler từ service, tạo routes từ handler.
Đây là kỹ thuật Dependency Injection: mỗi phần nhận thứ nó cần qua tham số của hàm `New...`, không tự tạo ra.

### 3.2. Dữ liệu (models)

**[internal/models/user.go](internal/models/user.go)**

- `User` là dữ liệu lưu trong database. Tag `json:"-"` ở trường `Password` nghĩa là không bao giờ đưa mật khẩu vào JSON.
- `CreateUserRequest` và `UpdateUserRequest` là dữ liệu client gửi lên.
  Tag như `binding:"required,email"` giúp Gin tự kiểm tra dữ liệu.
- Lý do tách request ra khỏi `User`: client không được tự đặt `uuid` hay `created_at`,
  và khi sửa thông tin thì mật khẩu không bắt buộc.

**[internal/models/event.go](internal/models/event.go)** chứa struct `UserEvent`, là tin nhắn gửi qua RabbitMQ,
cùng 3 hằng số cho 3 loại sự kiện: tạo, sửa, xóa.

### 3.3. Lưu trữ dữ liệu (repository và database)

**[internal/repository/interface.go](internal/repository/interface.go)** khai báo interface `UserRepository`
gồm 5 thao tác: `FindAll`, `FindByUUID`, `Create`, `Update`, `Delete`.
File cũng khai báo 2 lỗi dùng chung là `ErrUserNotFound` và `ErrEmailExists`.
Service chỉ biết interface này, không cần biết dữ liệu nằm trong RAM hay PostgreSQL.

**[internal/repository/postgres_user_repository.go](internal/repository/postgres_user_repository.go)** lưu vào PostgreSQL
bằng thư viện chuẩn `database/sql`:

- `QueryContext` dùng cho câu SELECT trả nhiều dòng, `QueryRowContext` cho một dòng,
  `ExecContext` cho INSERT, UPDATE, DELETE.
- `$1`, `$2` là tham số. Giá trị được gửi riêng khỏi câu SQL nên không bị tấn công SQL injection.
- `RowsAffected() == 0` nghĩa là không có dòng nào bị sửa hoặc xóa, tức là không tìm thấy người dùng.
- Mã lỗi `23505` của PostgreSQL nghĩa là trùng giá trị cột UNIQUE. Repository đổi nó thành `ErrEmailExists`.

**[internal/repository/memory_user_repository.go](internal/repository/memory_user_repository.go)** lưu trong một slice trong RAM.
File dùng `sync.RWMutex` vì nhiều request chạy cùng lúc trên nhiều goroutine.
`RLock` dùng khi đọc, cho phép nhiều goroutine đọc cùng lúc. `Lock` dùng khi ghi, chỉ một goroutine được ghi.

**[internal/database/postgres.go](internal/database/postgres.go)** mở kết nối bằng `sql.Open`,
kiểm tra kết nối bằng `PingContext`, rồi tạo bảng `users` nếu chưa có.
Dòng import `_ "github.com/jackc/pgx/v5/stdlib"` đăng ký driver pgx để `database/sql` nói chuyện được với PostgreSQL.

### 3.4. Logic nghiệp vụ (service)

**[internal/service/interface.go](internal/service/interface.go)** khai báo các interface:
`UserService`, `EventService`, `EventPublisher` và `EventStore`.

**[internal/service/user_service.go](internal/service/user_service.go)**

- `CreateUser` băm mật khẩu bằng bcrypt, tạo UUID, chuẩn hóa email.
- `UpdateUser` lấy người dùng cũ rồi sửa thông tin. Mật khẩu chỉ đổi khi client gửi mật khẩu mới.
- `DeleteUser` lấy người dùng trước để có email ghi vào sự kiện, rồi mới xóa.
- `publishEvent` gửi sự kiện. Nếu gửi lỗi thì chỉ ghi log, vì dữ liệu đã được lưu thành công rồi.
- `convertRepoError` đổi lỗi của repository thành `AppError` kèm mã lỗi.
  Không tìm thấy thành mã `NOT_FOUND` và HTTP 404, trùng email thành mã `CONFLICT` và HTTP 409.

**[internal/service/event_service.go](internal/service/event_service.go)** kiểm tra `limit` phải từ 1 tới 100,
rồi đọc các sự kiện mới nhất từ file.

### 3.5. Xử lý HTTP (handler, routes, middleware)

**[internal/handler/user_handler.go](internal/handler/user_handler.go)** có một hàm cho mỗi endpoint. Các hàm đều theo cùng một mẫu:
đọc dữ liệu, gọi service, có lỗi thì gọi `utils.ResponseError`, thành công thì gọi `utils.ResponseSuccess`.

- `getUUIDParam` kiểm tra uuid trên URL có đúng định dạng không.
- `ctx.Request.Context()` truyền context của request xuống database.
  Nếu client hủy request giữa chừng, câu truy vấn cũng dừng theo.

**[internal/handler/event_handler.go](internal/handler/event_handler.go)** xử lý `GET /api/v1/events`.
Hàm đọc tham số `limit` trên URL và đổi từ chữ sang số bằng `strconv.Atoi`.

**[internal/handler/health_handler.go](internal/handler/health_handler.go)** xử lý `GET /health`, trả về `{"status":"ok"}`.
Docker gọi endpoint này để biết app còn sống không.

**[internal/routes/routes.go](internal/routes/routes.go)** đăng ký các đường dẫn.
`/health` và `/swagger/` thì ai cũng vào được. Nhóm `/api/v1` phải đi qua 3 middleware.
**[user_routes.go](internal/routes/user_routes.go)** và **[event_routes.go](internal/routes/event_routes.go)** khai báo đường dẫn của từng module.

**[internal/middleware/logger_middleware.go](internal/middleware/logger_middleware.go)** ghi mỗi request và response
vào file `logs/http.log` dạng JSON. Mật khẩu và API key được thay bằng `******` trước khi ghi.

**[internal/middleware/rate_limiter_middleware.go](internal/middleware/rate_limiter_middleware.go)** giới hạn mỗi IP
chỉ được 5 request mỗi giây. `CleanupClients` là goroutine chạy nền, mỗi phút xóa các IP không còn hoạt động.
Goroutine này dùng `select` để dừng lại khi `ctx` bị hủy lúc tắt server.

**[internal/middleware/api_key_middleware.go](internal/middleware/api_key_middleware.go)** so sánh header `X-API-Key`
với khóa trong cấu hình. Thiếu header thì trả 400, sai khóa thì trả 401.
`ctx.AbortWithStatusJSON` dừng request lại, còn `ctx.Next()` cho request đi tiếp.

### 3.6. Message broker và file văn bản

**[internal/broker/broker.go](internal/broker/broker.go)** khai báo interface `Broker` gồm 3 hàm: `Publish`, `Consume`, `Close`.

**[internal/broker/rabbitmq.go](internal/broker/rabbitmq.go)** dùng thư viện amqp091-go:

- `amqp.Dial` mở kết nối TCP tới RabbitMQ.
- `QueueDeclare` tạo hàng đợi `user_events` nếu chưa có.
- `Publish` đổi sự kiện thành JSON bằng `json.Marshal` rồi gửi đi. Hàm có khóa mutex vì nhiều request có thể gửi cùng lúc.
- `Consume` nhận tin nhắn qua một channel của Go tên `deliveries`.
  Hàm dùng `select` để vừa chờ tin nhắn vừa chờ tín hiệu dừng. `json.Unmarshal` đọc JSON thành struct.

**[internal/broker/memory.go](internal/broker/memory.go)** là bản thay thế khi không có RabbitMQ:
một channel của Go chứa được 100 sự kiện. `Publish` gửi vào channel, `Consume` đọc từ channel.
Đây là ví dụ đơn giản nhất của mô hình producer và consumer.

**[internal/eventlog/file_log.go](internal/eventlog/file_log.go)** đọc và ghi file văn bản:

- `Append` mở file với cờ `os.O_APPEND|os.O_CREATE|os.O_WRONLY`, nghĩa là ghi nối vào cuối và tự tạo file nếu chưa có.
  Hàm ghi một dòng bằng `fmt.Fprintln`.
- `ReadLast` đọc từng dòng bằng `bufio.Scanner`, tách các cột bằng `strings.Split`, rồi lấy N dòng cuối.
- Mỗi dòng trong file có dạng: `2026-12-10T08:00:00Z | user.created | <uuid> | a@gmail.com`

### 3.7. Tiện ích

**[internal/utils/errors.go](internal/utils/errors.go)** định nghĩa `AppError` gồm thông báo, mã lỗi và lỗi gốc.
`ResponseError` chọn HTTP status theo mã lỗi. `ResponseSuccess` trả về `{"status":"success","data":...}`.
Hàm `Unwrap` giúp `errors.Is` và `errors.As` nhìn thấy lỗi gốc bên trong.

**[internal/utils/convert.go](internal/utils/convert.go)** có `CamelToSnake` đổi `CreatedAt` thành `created_at`,
và `NormalizeString` bỏ khoảng trắng hai đầu rồi đổi thành chữ thường.

**[validation/validation.go](validation/validation.go)** đổi lỗi kiểm tra dữ liệu của Gin thành thông báo tiếng Việt cho từng trường.

### 3.8. Swagger

- **[docs/swagger.yaml](docs/swagger.yaml)** mô tả toàn bộ API theo chuẩn OpenAPI 3: đường dẫn, dữ liệu gửi lên, dữ liệu trả về, các mã lỗi.
- **[docs/index.html](docs/index.html)** là trang Swagger UI. Trang tải thư viện giao diện từ Internet rồi đọc file swagger.yaml.
- **[docs/docs.go](docs/docs.go)** dùng `//go:embed` nhúng 2 file trên vào file chạy.
  Nhờ vậy chạy chương trình ở đâu cũng có Swagger, không cần mang theo thư mục docs.

### 3.9. Docker, CI/CD và các file cấu hình

**[Dockerfile](Dockerfile)** build theo 2 giai đoạn.
Giai đoạn 1 dùng image golang để build ra file chạy. Giai đoạn 2 chỉ copy file chạy vào image alpine nhỏ gọn.
Kết quả là image cuối cùng chỉ khoảng 70 MB, trong khi image golang dùng để build nặng vài trăm MB.
App trong container chạy bằng user thường thay vì root cho an toàn.

**[docker-compose.yml](docker-compose.yml)** chạy 3 container: `api`, `postgres`, `rabbitmq`.

- `depends_on` với `service_healthy` bắt app chờ tới khi database và RabbitMQ sẵn sàng mới chạy.
- `volumes` giữ dữ liệu lại khi container bị xóa.
- Trong Docker, app gọi database bằng tên `postgres` thay vì `localhost`, vì mỗi container là một máy riêng.

**[.github/workflows/ci-cd.yml](.github/workflows/ci-cd.yml)** được GitHub tự chạy mỗi khi push code:

- Job `test` bật PostgreSQL và RabbitMQ, kiểm tra format, chạy `go vet`, chạy test với `-race`, rồi build.
- Job `docker` chỉ chạy khi push vào `main` hoặc `master` và job test đã thành công.
  Job này build Docker image và đẩy lên GitHub Container Registry.

**[.env.example](.env.example)** là file cấu hình mẫu. File `.env` chứa cấu hình thật, có API key, nên không được đưa lên Git.

**[.gitignore](.gitignore)** và **[.dockerignore](.dockerignore)** liệt kê các file mà Git và Docker bỏ qua.

### 3.10. Test

| File | Kiểm tra gì |
|---|---|
| [user_service_test.go](internal/service/user_service_test.go) | Logic nghiệp vụ. Dùng repository RAM và `fakePublisher` thay cho broker thật |
| [user_handler_test.go](internal/handler/user_handler_test.go) | Gửi request giả bằng `httptest`, kiểm tra status và JSON trả về |
| [memory_user_repository_test.go](internal/repository/memory_user_repository_test.go) | 100 goroutine cùng ghi không mất dữ liệu. 50 goroutine cùng đăng ký một email thì chỉ 1 thành công |
| [postgres_user_repository_test.go](internal/repository/postgres_user_repository_test.go) | Thêm, xem, sửa, xóa với PostgreSQL thật. Chỉ chạy khi có `TEST_DATABASE_URL` |
| [broker_test.go](internal/broker/broker_test.go) | Gửi rồi nhận lại sự kiện, cả bản channel lẫn bản RabbitMQ |
| [file_log_test.go](internal/eventlog/file_log_test.go) | Ghi rồi đọc lại file, bỏ qua dòng sai định dạng |

---

## 4. Các kiến thức Go dùng trong project

| Kiến thức | Ý nghĩa ngắn gọn | Xem ở đâu |
|---|---|---|
| module, package | `go.mod` khai báo module `lesson5`. Mỗi thư mục là một package | [go.mod](go.mod), thư mục `internal/` |
| struct tag | Ghi chú cho thư viện: tên trường JSON, quy tắc kiểm tra | [models/user.go](internal/models/user.go) |
| interface | Danh sách hàm cần có. Struct nào có đủ các hàm đó thì dùng được thay nhau | [repository/interface.go](internal/repository/interface.go), [broker/broker.go](internal/broker/broker.go) |
| goroutine | `go func() { ... }()` chạy hàm song song với phần còn lại | Hàm `Run` trong [app.go](internal/app/app.go) |
| channel | Ống truyền dữ liệu an toàn giữa các goroutine | [broker/memory.go](internal/broker/memory.go) |
| select | Chờ nhiều channel cùng lúc, channel nào có dữ liệu trước thì xử lý trước | [broker/memory.go](internal/broker/memory.go), [rate_limiter_middleware.go](internal/middleware/rate_limiter_middleware.go) |
| Mutex, RWMutex | Khóa để chỉ một goroutine sửa dữ liệu tại một thời điểm | [memory_user_repository.go](internal/repository/memory_user_repository.go), [file_log.go](internal/eventlog/file_log.go) |
| WaitGroup | Chờ một nhóm goroutine chạy xong | Hàm `Run` trong [app.go](internal/app/app.go) |
| context | Báo cho các goroutine biết lúc nào phải dừng, hoặc đặt thời gian chờ tối đa | [app.go](internal/app/app.go), [database/postgres.go](internal/database/postgres.go) |
| defer | Chạy một lệnh khi hàm kết thúc, thường dùng để `Unlock` hoặc `Close` | Hầu hết các file |
| xử lý lỗi | `errors.Is` và `errors.As` kiểm tra lỗi gốc nằm bên trong | `convertRepoError` trong [user_service.go](internal/service/user_service.go) |
| go:embed | Nhúng file vào trong file chạy lúc build | [docs/docs.go](docs/docs.go) |

Ví dụ ngắn về goroutine, channel và select, rút gọn từ [broker/memory.go](internal/broker/memory.go):

```go
events := make(chan models.UserEvent, 100) // channel chứa được 100 sự kiện

// Goroutine worker: đọc mãi từ channel cho tới khi ctx bị hủy
go func() {
	for {
		select {
		case event := <-events: // có sự kiện mới
			fmt.Println("Nhận:", event.Type)
		case <-ctx.Done(): // server đang tắt
			return
		}
	}
}()

events <- models.UserEvent{Type: "user.created"} // gửi sự kiện từ goroutine khác
```

---

## 5. Nên đọc code theo thứ tự nào

1. [internal/models/](internal/models/): xem dữ liệu trông như thế nào.
2. [repository/interface.go](internal/repository/interface.go) và [memory_user_repository.go](internal/repository/memory_user_repository.go): bản lưu trữ dễ hiểu nhất.
3. [user_service.go](internal/service/user_service.go): logic nghiệp vụ.
4. [user_handler.go](internal/handler/user_handler.go): cách nhận request và trả JSON.
5. [routes.go](internal/routes/routes.go) và thư mục [middleware/](internal/middleware/).
6. [app.go](internal/app/app.go): cách mọi thứ được nối lại và chạy song song.
7. [postgres_user_repository.go](internal/repository/postgres_user_repository.go), [rabbitmq.go](internal/broker/rabbitmq.go), [file_log.go](internal/eventlog/file_log.go).
8. [Dockerfile](Dockerfile), [docker-compose.yml](docker-compose.yml), [ci-cd.yml](.github/workflows/ci-cd.yml).

---

## 6. Một số câu thầy cô có thể hỏi

**Tại sao repository phải dùng interface?**
Để đổi nơi lưu dữ liệu mà không phải sửa service. Khi test, ta dùng bản RAM nên không cần database thật.

**Vì sao repository RAM cần mutex?**
Mỗi request được xử lý trên một goroutine riêng. Nếu hai goroutine cùng sửa một slice mà không có khóa,
dữ liệu có thể bị hỏng. Lỗi này gọi là data race, và lệnh `go test -race` phát hiện được nó.

**Graceful shutdown là gì?**
Khi nhận lệnh tắt, server không tắt ngay mà ngừng nhận request mới,
chờ các request đang chạy xong rồi mới đóng kết nối. Nhờ vậy không request nào bị cắt ngang.

**Tại sao không lưu mật khẩu gốc?**
Nếu database bị lộ, kẻ xấu sẽ thấy mật khẩu của mọi người.
bcrypt băm mật khẩu theo một chiều, nên không thể dịch ngược ra mật khẩu gốc.

**RabbitMQ dùng để làm gì?**
Để tách việc phụ khỏi request chính. API lưu dữ liệu xong là trả lời ngay,
còn việc phụ như ghi lịch sử hay gửi email thì worker làm sau. Worker có chậm thì API vẫn trả lời nhanh.

**`$1` trong câu SQL để làm gì?**
Để chống SQL injection. Giá trị người dùng nhập được gửi riêng, không ghép thẳng vào câu SQL.

**Tại sao Dockerfile có 2 giai đoạn?**
Công cụ build chỉ cần lúc build. Image cuối chỉ chứa file chạy nên nhỏ hơn nhiều, tải và triển khai nhanh hơn.
