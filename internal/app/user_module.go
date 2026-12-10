package app

import (
	"lesson5/internal/handler"
	"lesson5/internal/repository"
	"lesson5/internal/routes"
	"lesson5/internal/service"
)

type UserModule struct {
	routes routes.Route
}

// NewUserModule nối các lớp của module người dùng: repository -> service -> handler -> routes.
func NewUserModule(userRepo repository.UserRepository, publisher service.EventPublisher) *UserModule {
	userService := service.NewUserService(userRepo, publisher)
	userHandler := handler.NewUserHandler(userService)
	userRoutes := routes.NewUserRoutes(userHandler)

	return &UserModule{
		routes: userRoutes,
	}
}

func (m *UserModule) Routes() routes.Route {
	return m.routes
}
