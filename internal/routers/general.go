package routers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/nesrucodex/mongodb/internal/controllers"
	"github.com/nesrucodex/mongodb/internal/db"
	"github.com/nesrucodex/mongodb/internal/service"
)

type GeneralRouter struct {
	db *db.DB
	controller *controllers.GeneralController
}


func NewGeneralRouter(db *db.DB) *GeneralRouter {
	return &GeneralRouter{
		db: db,
		controller: controllers.NewGeneralController(service.NewGeneralService(db)),
	}
}

func (r * GeneralRouter) Setup(router fiber.Router) {
	router.Get("/health", r.controller.HealthCheck)
}



