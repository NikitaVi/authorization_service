package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
	"log"
	"strconv"
	"time"
)

type Config struct {
	Env      string `env:"ENV" env-default:"local"`
	DB       DBConfig
	GRPC     GRPCConfig
	TokenTTL time.Duration `env:"TOKEN_TTL" env-default:"1h"`
}

type GRPCConfig struct {
	Port    int           `env:"GRPC_PORT" env-required:"true"`
	Timeout time.Duration `env:"GRPC_TIMEOUT"`
}

type DBConfig struct {
	Port     int    `env:"PG_PORT" env-required:"true"`
	User     string `env:"PG_USER" env-required:"true"`
	Name     string `env:"PG_DATABASE_NAME" env-required:"true"`
	Password string `env:"PG_PASSWORD" env-required:"true"`
	DSN      string
}

func MustLoad() *Config {

	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: .env file not loaded:", err)
	}

	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		panic("failed to read config: " + err.Error())
	}

	stringPort := strconv.Itoa(cfg.DB.Port)

	cfg.DB.DSN = "postgres://" + cfg.DB.User + ":" + cfg.DB.Password + "@localhost:" + stringPort + "/" + cfg.DB.Name + "?sslmode=disable"

	return &cfg
}
