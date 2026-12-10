package app

import (
	"context"
	"database/sql"
	"errors"
	"lesson5/internal/broker"
	"lesson5/internal/config"
	"lesson5/internal/database"
	"lesson5/internal/eventlog"
	"lesson5/internal/middleware"
	"lesson5/internal/models"
	"lesson5/internal/repository"
	"lesson5/internal/routes"
	"lesson5/validation"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

type Module interface {
	Routes() routes.Route
}

type Application struct {
	config   *config.Config
	router   *gin.Engine
	db       *sql.DB // nil khi lưu dữ liệu trong RAM
	broker   broker.Broker
	eventLog *eventlog.FileLog
}

// NewApplication tạo các thành phần của ứng dụng và nối chúng lại với nhau.
func NewApplication(cfg *config.Config) (*Application, error) {
	if err := validation.InitValidator(); err != nil {
		return nil, err
	}

	// 1. Nơi lưu dữ liệu: PostgreSQL nếu có DATABASE_URL, nếu không thì dùng RAM
	var db *sql.DB
	var userRepo repository.UserRepository
	if cfg.DatabaseURL != "" {
		var err error
		db, err = database.Connect(cfg.DatabaseURL)
		if err != nil {
			return nil, err
		}
		userRepo = repository.NewPostgresUserRepository(db)
		log.Println("Lưu dữ liệu trong PostgreSQL")
	} else {
		userRepo = repository.NewInMemoryUserRepository()
		log.Println("DATABASE_URL trống: lưu dữ liệu trong RAM")
	}

	// 2. Message broker: RabbitMQ nếu có RABBITMQ_URL, nếu không thì dùng channel của Go
	var eventBroker broker.Broker
	if cfg.RabbitMQURL != "" {
		var err error
		eventBroker, err = broker.NewRabbitMQBroker(cfg.RabbitMQURL, broker.UserEventsQueue)
		if err != nil {
			closeDB(db)
			return nil, err
		}
		log.Println("Gửi sự kiện qua RabbitMQ")
	} else {
		eventBroker = broker.NewMemoryBroker()
		log.Println("RABBITMQ_URL trống: dùng hàng đợi trong bộ nhớ")
	}

	// 3. File văn bản lưu lịch sử sự kiện
	eventLog, err := eventlog.NewFileLog(filepath.Join(cfg.LogDir, "events.log"))
	if err != nil {
		closeDB(db)
		eventBroker.Close()
		return nil, err
	}

	// 4. Tạo các module và đăng ký route
	modules := []Module{
		NewUserModule(userRepo, eventBroker),
		NewEventModule(eventLog),
	}
	r := gin.Default()
	routes.RegisterRoutes(r, cfg, getModuleRoutes(modules)...)

	return &Application{
		config:   cfg,
		router:   r,
		db:       db,
		broker:   eventBroker,
		eventLog: eventLog,
	}, nil
}

// Run chạy HTTP server và các goroutine nền, cho tới khi nhận tín hiệu tắt (Ctrl+C hoặc docker stop).
// Khi tắt, server ngừng nhận request mới và chờ các request đang chạy xong (graceful shutdown).
func (a *Application) Run() error {
	// ctx bị hủy khi chương trình nhận tín hiệu tắt
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// WaitGroup dùng để chờ các goroutine nền kết thúc trước khi thoát
	var wg sync.WaitGroup

	// Goroutine nền 1: nhận sự kiện từ broker và ghi vào file văn bản
	wg.Add(1)
	go func() {
		defer wg.Done()
		a.runEventWorker(ctx)
	}()

	// Goroutine nền 2: định kỳ dọn bộ đếm của rate limiter
	wg.Add(1)
	go func() {
		defer wg.Done()
		middleware.CleanupClients(ctx)
	}()

	// HTTP server chạy trong goroutine riêng. Lỗi (nếu có) được gửi về qua channel.
	server := &http.Server{
		Addr:              a.config.ServerAddress,
		Handler:           a.router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Server chạy tại %s. Swagger UI: http://localhost%s/swagger/", a.config.ServerAddress, a.config.ServerAddress)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Chờ một trong hai: có tín hiệu tắt, hoặc server bị lỗi
	var runErr error
	select {
	case <-ctx.Done():
		log.Println("Nhận tín hiệu tắt, đang dừng server...")
	case runErr = <-serverErr:
		stop() // hủy ctx để các goroutine nền dừng lại
	}

	// Cho các request đang xử lý tối đa 10 giây để hoàn thành
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Lỗi khi tắt server: %v", err)
	}

	wg.Wait()
	a.broker.Close()
	closeDB(a.db)
	log.Println("Đã tắt server")
	return runErr
}

// runEventWorker nhận sự kiện từ broker và ghi từng sự kiện vào file events.log.
func (a *Application) runEventWorker(ctx context.Context) {
	err := a.broker.Consume(ctx, func(event models.UserEvent) {
		if err := a.eventLog.Append(event); err != nil {
			log.Printf("Ghi sự kiện vào file thất bại: %v", err)
		}
	})
	if err != nil {
		log.Printf("Worker nhận sự kiện bị dừng: %v", err)
	}
}

func getModuleRoutes(modules []Module) []routes.Route {
	routeList := make([]routes.Route, len(modules))
	for i, module := range modules {
		routeList[i] = module.Routes()
	}
	return routeList
}

func closeDB(db *sql.DB) {
	if db != nil {
		db.Close()
	}
}
