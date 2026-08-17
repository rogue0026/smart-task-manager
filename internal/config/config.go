package config

import (
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTP struct {
	Host         string        `env:"HTTP_HOST" env-default:"0.0.0.0"`
	Port         string        `env:"HTTP_PORT" env-default:"8080"`
	ReadTimeout  time.Duration `env:"HTTP_READ_TIMEOUT" env-default:"5s"`
	WriteTimeout time.Duration `env:"HTTP_WRITE_TIMEOUT" env-default:"5s"`
}

type Config struct {
	LogLevel   string `env:"LOG_LEVEL" env-default:"info"`
	HttpConfig HTTP
}

func Load() (*Config, error) {
	c := Config{}
	err := cleanenv.ReadEnv(&c)
	if err != nil {
		return nil, err
	}

	return &c, nil
}
