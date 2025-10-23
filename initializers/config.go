package initializers

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	JwtSecret     string
	JwtExpiration time.Duration
	JwtMaxAge     int
}

func LoadConfig() (Config, error) {
	if err := godotenv.Load(); err != nil {
		return Config{}, err
	}
	expiresIn, err := time.ParseDuration(os.Getenv("JWT_EXPIRATION"))
	if err != nil {
		return Config{}, err
	}
	maxAge := 3600
	if os.Getenv("JWT_MAX_AGE") != "" {
		fmt.Sscanf(os.Getenv("JWT_MAX_AGE"), "%d", &maxAge)
	}
	return Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JwtSecret:     os.Getenv("JWT_SECRET"),
		JwtExpiration: expiresIn,
		JwtMaxAge:     maxAge,
	}, nil
}
