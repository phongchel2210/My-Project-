package handler

import (
	"lesson5/internal/models"
	"lesson5/internal/service"
	"lesson5/internal/utils"
	"lesson5/validation"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

// GetAllUsers xử lý GET /api/v1/users
func (uh *UserHandler) GetAllUsers(ctx *gin.Context) {
	users, err := uh.service.GetAllUsers(ctx.Request.Context())
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	utils.ResponseSuccess(ctx, http.StatusOK, users)
}

// CreateUser xử lý POST /api/v1/users
func (uh *UserHandler) CreateUser(ctx *gin.Context) {
	var req models.CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, validation.HandleValidationErrors(err))
		return
	}

	createdUser, err := uh.service.CreateUser(ctx.Request.Context(), req)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	utils.ResponseSuccess(ctx, http.StatusCreated, createdUser)
}

// GetUserByUUID xử lý GET /api/v1/users/:uuid
func (uh *UserHandler) GetUserByUUID(ctx *gin.Context) {
	id, ok := getUUIDParam(ctx)
	if !ok {
		return
	}

	user, err := uh.service.GetUserByUUID(ctx.Request.Context(), id)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	utils.ResponseSuccess(ctx, http.StatusOK, user)
}

// UpdateUser xử lý PUT /api/v1/users/:uuid
func (uh *UserHandler) UpdateUser(ctx *gin.Context) {
	id, ok := getUUIDParam(ctx)
	if !ok {
		return
	}

	var req models.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, validation.HandleValidationErrors(err))
		return
	}

	updatedUser, err := uh.service.UpdateUser(ctx.Request.Context(), id, req)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	utils.ResponseSuccess(ctx, http.StatusOK, updatedUser)
}

// DeleteUser xử lý DELETE /api/v1/users/:uuid. Thành công thì trả 204 No Content.
func (uh *UserHandler) DeleteUser(ctx *gin.Context) {
	id, ok := getUUIDParam(ctx)
	if !ok {
		return
	}

	if err := uh.service.DeleteUser(ctx.Request.Context(), id); err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

// getUUIDParam lấy tham số :uuid trên URL và kiểm tra đúng định dạng UUID.
// Nếu sai thì trả lỗi 400 cho client và trả về ok = false.
func getUUIDParam(ctx *gin.Context) (string, bool) {
	parsed, err := uuid.Parse(ctx.Param("uuid"))
	if err != nil {
		utils.ResponseError(ctx, utils.NewError("uuid is invalid", utils.ErrCodeBadRequest))
		return "", false
	}
	return parsed.String(), true
}
