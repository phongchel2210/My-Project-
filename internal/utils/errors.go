package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorCode string

const (
	ErrCodeBadRequest ErrorCode = "BAD_REQUEST"
	ErrCodeNotFound   ErrorCode = "NOT_FOUND"
	ErrCodeConflict   ErrorCode = "CONFLICT"
	ErrCodeInternal   ErrorCode = "INTERNAL_SERVER_ERROR"
)

// AppError là lỗi của ứng dụng, mang theo mã lỗi để chọn HTTP status trả về.
type AppError struct {
	Message string
	Code    ErrorCode
	Err     error // lỗi gốc (có thể nil)
}

func NewError(message string, code ErrorCode) error {
	return &AppError{
		Message: message,
		Code:    code,
	}
}

func WrapError(err error, message string, code ErrorCode) error {
	return &AppError{
		Err:     err,
		Message: message,
		Code:    code,
	}
}

func (ae *AppError) Error() string {
	if ae.Err != nil {
		return ae.Message + ": " + ae.Err.Error()
	}
	return ae.Message
}

// Unwrap giúp errors.Is và errors.As nhìn thấy lỗi gốc bên trong.
func (ae *AppError) Unwrap() error {
	return ae.Err
}

// ResponseError trả lỗi về cho client dưới dạng JSON.
func ResponseError(ctx *gin.Context, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		response := gin.H{
			"error": appErr.Message,
			"code":  appErr.Code,
		}
		if appErr.Err != nil {
			response["detail"] = appErr.Err.Error()
		}
		ctx.JSON(httpStatusFromCode(appErr.Code), response)
		return
	}

	ctx.JSON(http.StatusInternalServerError, gin.H{
		"error": err.Error(),
		"code":  ErrCodeInternal,
	})
}

func httpStatusFromCode(code ErrorCode) int {
	switch code {
	case ErrCodeBadRequest:
		return http.StatusBadRequest
	case ErrCodeNotFound:
		return http.StatusNotFound
	case ErrCodeConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// ResponseSuccess trả dữ liệu về cho client dưới dạng {"status": "success", "data": ...}.
func ResponseSuccess(ctx *gin.Context, status int, data any) {
	ctx.JSON(status, gin.H{
		"status": "success",
		"data":   data,
	})
}
