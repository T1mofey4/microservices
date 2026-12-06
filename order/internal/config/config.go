package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"

	"github.com/T1mofey4/microservices/order/internal/config/env"
)

var appConfig *config

type config struct {
	Logger        LoggerConfig
	OrderHTTP     OrderHTTPConfig
	InventoryGRPC InventoryGRPCConfig
	PaymentGRPC   PaymentGRPCConfig
	Postgres      PostgresConfig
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

	orderHTTPConfig, err := env.NewOrderHTTPConfig()
	if err != nil {
		return err
	}

	inventoryGRPCConfig, err := env.NewInventoryGRPCConfig()
	if err != nil {
		return err
	}

	paymentGRPCConfig, err := env.NewPaymentGRPCConfig()
	if err != nil {
		return err
	}

	postgresConfig, err := env.NewPostgresConfig()
	if err != nil {
		return err
	}

	appConfig = &config{
		Logger:        loggerConfig,
		OrderHTTP:     orderHTTPConfig,
		InventoryGRPC: inventoryGRPCConfig,
		PaymentGRPC:   paymentGRPCConfig,
		Postgres:      postgresConfig,
	}

	return nil
}

func AppConfig() *config {
	return appConfig
}
