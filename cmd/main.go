package main

import (
	"context"
	"fmt"

	"github.com/nesrucodex/mongodb/cmd/api"
	"github.com/nesrucodex/mongodb/internal/config"
	"github.com/nesrucodex/mongodb/internal/db"
	"github.com/nesrucodex/mongodb/internal/logger"
	"github.com/nesrucodex/mongodb/internal/utils"
)


func main() {
	ctx,cancel := context.WithCancel(context.Background())
	logger:= initLogger(cancel)
	config := initConfig(cancel)
	db := initDB(config, cancel)
	api := initApi(config, db, logger)


	go func(ctx context.Context) {
		cleanup := func ()  {
			api.Shutdown()
			db.Close(context.Background())
			logger.Close()
		}
		select {
		case <-utils.WaitForInterrupt(): 
			cleanup()
			return
		case <-ctx.Done():
			cleanup()
			return	
		}
	}(ctx)
}

func initLogger(cancel context.CancelFunc) (*logger.Logger) {
	logger, err := logger.New("logs")
	if err != nil {
		fmt.Println(fmt.Errorf("initialize logger: %w", err))
		cancel()
	}

	return logger
}

func initConfig(cancel context.CancelFunc) (*config.Config) {
	config, err := config.Load()
	if err != nil {
		fmt.Println(fmt.Errorf("initialize configuration: %w", err))
		cancel()
	}

	return config
}

func initDB(config *config.Config, cancel context.CancelFunc) (*db.DB) {
	db, err := db.New(config.MongoURI, config.MongoDatabase)
	if err != nil {
		 fmt.Println(fmt.Errorf("initialize database: %w", err))
		 cancel()
	}

	return db
}

func initApi(config *config.Config, db *db.DB, logger *logger.Logger) (*api.Api) {
	api := api.NewApi(config, db, logger)
	api.Start()

	return api
}

