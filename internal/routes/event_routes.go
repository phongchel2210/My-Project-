package routes

import (
	"lesson5/internal/handler"

	"github.com/gin-gonic/gin"
)

type EventRoutes struct {
	handler *handler.EventHandler
}

func NewEventRoutes(handler *handler.EventHandler) *EventRoutes {
	return &EventRoutes{handler: handler}
}

func (er *EventRoutes) Register(r *gin.RouterGroup) {
	r.GET("/events", er.handler.GetEvents)
}
