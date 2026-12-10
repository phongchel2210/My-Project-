package handler

import (
	"lesson5/internal/service"
	"lesson5/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	service service.EventService
}

func NewEventHandler(service service.EventService) *EventHandler {
	return &EventHandler{service: service}
}

// GetEvents xử lý GET /api/v1/events?limit=20: trả về các sự kiện mới nhất.
func (eh *EventHandler) GetEvents(ctx *gin.Context) {
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if err != nil {
		utils.ResponseError(ctx, utils.NewError("limit must be a number", utils.ErrCodeBadRequest))
		return
	}

	events, err := eh.service.GetRecentEvents(limit)
	if err != nil {
		utils.ResponseError(ctx, err)
		return
	}
	utils.ResponseSuccess(ctx, http.StatusOK, events)
}
