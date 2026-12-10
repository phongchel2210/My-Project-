// Package docs nhúng tài liệu API (Swagger) vào file chạy của chương trình.
package docs

import (
	"embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

// go:embed đưa 2 file này vào trong binary lúc build, nên khi chạy không cần thư mục docs/.
// Nếu đổi tên file thì phải sửa cả dòng dưới đây.
//
//go:embed swagger.yaml index.html
var files embed.FS

// RegisterSwagger phục vụ Swagger UI tại /swagger/ và file đặc tả tại /swagger/swagger.yaml.
func RegisterSwagger(r *gin.Engine) {
	r.StaticFS("/swagger", http.FS(files))
}
