package env

import (
	"fmt"
	"net"

	"github.com/caarlos0/env/v11"
)

type mongoEnvConfig struct {
	Host     string `env:"MONGO_HOST,required"`
	Port     string `env:"MONGO_PORT,required"`
	Database string `env:"MONGO_DATABASE,required"`
}

type mongoConfig struct {
	raw mongoEnvConfig
}

func NewMongoConfig() (*mongoConfig, error) {
	var raw mongoEnvConfig
	if err := env.Parse(&raw); err != nil {
		return nil, fmt.Errorf("mongo config parse failed: %w", err)
	}

	return &mongoConfig{raw: raw}, nil
}

func (cfg *mongoConfig) URI() string {
	return fmt.Sprintf("mongodb://%s", net.JoinHostPort(cfg.raw.Host, cfg.raw.Port))
}

func (cfg *mongoConfig) Database() string {
	return cfg.raw.Database
}
