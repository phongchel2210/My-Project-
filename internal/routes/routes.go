package routes

import (
	"lesson5/docs"
	"lesson5/internal/config"
	"lesson5/internal/handler"
	"lesson5/internal/middleware"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type Route interface {
	Register(r *gin.RouterGroup)
}

// RegisterRoutes gắn middleware và route của tất cả module vào router.
func RegisterRoutes(r *gin.Engine, cfg *config.Config, routes ...Route) {
	// Các route công khai, không cần API key
	r.GET("/health", handler.HealthCheck)
	docs.RegisterSwagger(r) // Swagger UI tại /swagger/

	// Các route /api/v1 đi qua lần lượt: ghi log -> giới hạn tốc độ -> kiểm tra API key
	api := r.Group("/api/v1",
		middleware.LoggerMiddleware(filepath.Join(cfg.LogDir, "http.log")),
		middleware.RateLimiterMiddleware(),
		middleware.ApiKeyMiddleware(cfg.APIKey),
	)
	for _, route := range routes {
		route.Register(api)
	}
}
