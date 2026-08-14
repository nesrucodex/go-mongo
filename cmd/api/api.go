package api

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/nesrucodex/mongodb/internal/config"
	"github.com/nesrucodex/mongodb/internal/db"
	dataLogger "github.com/nesrucodex/mongodb/internal/logger"
	"github.com/nesrucodex/mongodb/internal/routers"
)

type Api struct {
	app    *fiber.App
	config *config.Config
	db     *db.DB
	logger *dataLogger.Logger
}

func NewApi(config *config.Config, db *db.DB, dataLogger *dataLogger.Logger) *Api {
	app := fiber.New(fiber.Config{
		AppName:       "MongoDB",
		CaseSensitive: false,
	})

	app.Use(logger.New())

	api := app.Group("/api")
	generalRouter := routers.NewGeneralRouter(db)
	userRouter := routers.NewUserRouter(db, config)

	// setup routes
	generalRouter.Setup(api)
	userRouter.Setup(api)

	return &Api{
		app:    app,
		config: config,
		db:     db,
		logger: dataLogger,
	}
}

func (api *Api) Start() error {
	port := strconv.Itoa(api.config.Port)
	api.logger.Info("api running on port" + port)
	return api.app.Listen(":" + port)
}

func (api *Api) Shutdown() {
	api.app.Shutdown()
}
