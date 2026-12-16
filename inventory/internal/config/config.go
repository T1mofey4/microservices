package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"

	"github.com/T1mofey4/microservices/inventory/internal/config/env"
)

var appConfig *config

type config struct {
	Logger        LoggerConfig
	InventoryGRPC InventoryGRPCConfig
	Mongo         MongoConfig
}

func Load(path ...string) error {
	err := godotenv.Load(path...)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to load env: %w", err)
	}

	loggerConfig, err := env.NewLoggerConfig()
	if err != nil {
		return err
	}

	inventoryGRPCConfig, err := env.NewInventoryGRPCConfig()
	if err != nil {
		return err
	}

	mongoConfig, err := env.NewMongoConfig()
	if err != nil {
		return err
	}

	appConfig = &config{
		Logger:        loggerConfig,
		InventoryGRPC: inventoryGRPCConfig,
		Mongo:         mongoConfig,
	}

	return nil
}

func AppConfig() *config {
	return appConfig
}
