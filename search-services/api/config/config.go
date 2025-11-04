package config

import (
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	LogLevel     string `yaml:"log_level" env:"LOG_LEVEL" env-default:"info"`
	WordsAddress string `yaml:"words_address" env:"WORDS_ADDRESS" env-default:"words:50051"`
	HTTPServer   struct {
		Address string        `yaml:"address" env:"HTTP_SERVER_ADDRESS" env-default:":8888"`
		Timeout time.Duration `yaml:"timeout" env:"HTTP_SERVER_TIMEOUT" env-default:"5s"`
	} `yaml:"http_server"`
}

func MustLoad(configPath string) Config {
	var cfg Config
	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
			log.Fatalf("cannot read config %q: %s", configPath, err)
		}
	}
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Printf("warning: cannot read env vars: %v", err)
	}
	return cfg
}
