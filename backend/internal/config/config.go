package config

import (
	"os"
	"strconv"
)

type Config struct {
	Addr           string
	PostgresDSN    string
	MongoURI       string
	RedisAddr      string
	MongoEnabled   bool
	SwaggerEnabled bool
}

func Load() Config {
	return Config{
		Addr:           env("ADDR", ":8080"),
		PostgresDSN:    env("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/livecoding?sslmode=disable"),
		MongoURI:       env("MONGO_URI", "mongodb://localhost:27017"),
		RedisAddr:      env("REDIS_ADDR", "localhost:6379"),
		MongoEnabled:   envBool("MONGO_ENABLED", true),
		SwaggerEnabled: envBool("SWAGGER_ENABLED", true),
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
