package app

import (
	"lesson5/internal/handler"
	"lesson5/internal/routes"
	"lesson5/internal/service"
)

type EventModule struct {
	routes routes.Route
}

// NewEventModule nối các lớp của module sự kiện: file log -> service -> handler -> routes.
func NewEventModule(store service.EventStore) *EventModule {
	eventService := service.NewEventService(store)
	eventHandler := handler.NewEventHandler(eventService)

	return &EventModule{
		routes: routes.NewEventRoutes(eventHandler),
	}
}

func (m *EventModule) Routes() routes.Route {
	return m.routes
}
