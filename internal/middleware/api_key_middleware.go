package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ApiKeyMiddleware chỉ cho request đi tiếp khi header X-API-Key đúng bằng expectedKey.
func ApiKeyMiddleware(expectedKey string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		apiKey := ctx.GetHeader("X-API-Key")
		if apiKey == "" {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Missing X-API-Key"})
			return
		}

		if apiKey != expectedKey {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid API Key"})
			return
		}

		ctx.Next()
	}
}
