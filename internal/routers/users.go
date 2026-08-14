package routers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/nesrucodex/mongodb/internal/config"
	"github.com/nesrucodex/mongodb/internal/controllers"
	"github.com/nesrucodex/mongodb/internal/db"
	"github.com/nesrucodex/mongodb/internal/service"
)

type UserRouter struct {
	db         *db.DB
	controller *controllers.UserController
}

func NewUserRouter(db *db.DB, cfg *config.Config) *UserRouter {
	return &UserRouter{
		db:         db,
		controller: controllers.NewUserController(service.NewUserService(db, cfg)),
	}
}

func (r *UserRouter) Setup(api fiber.Router) {
	usersRouter := api.Group("/users")
	usersRouter.Get("/", r.controller.GetUsers)
	usersRouter.Post("/", r.controller.CreateUser)
	usersRouter.Post("/login", r.controller.Login)
}
