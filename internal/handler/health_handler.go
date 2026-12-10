package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthCheck xử lý GET /health: dùng để Docker và CI kiểm tra server còn sống.
func HealthCheck(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}
