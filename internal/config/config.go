package config

import "github.com/sikozonpc/ecom/internal/env"

type Config struct {
	Addr string
	DB   DBConfig
}

type DBConfig struct {
	DSN string
}

// Load reads configuration from environment variables with sane defaults.
func Load() Config {
	return Config{
		Addr: env.GetString("SERVER_ADDR", ":8080"),
		DB: DBConfig{
			DSN: env.GetString(
				"GOOSE_DBSTRING",
				"host=localhost user=postgres password=postgres dbname=ecom sslmode=disable",
			),
		},
	}
}
