package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Server  ServerConf
	Storage StorageConf
	Logger  LoggerConfig
}

type StorageConf struct {
	Host     string `env:"PG_HOST,required"`
	Port     string `env:"PG_PORT,required"`
	Username string `env:"PG_USERNAME,required"`
	Password string `env:"PG_PASSWORD,required"`
	Database string `env:"PG_DB,required"`
}

type ServerConf struct {
	Port string `env:"SERVER_PORT,required"`
}

type LoggerConfig struct {
	Level       string `env:"LOG_LEVEL,required"`       // debug, info, warn, error
	Development bool   `env:"LOG_DEVELOPMENT,required"` // true / false
	Encoding    string `env:"LOG_ENCODDING,required"`   // console / json
}

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
