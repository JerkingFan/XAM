package config

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// LoadEnv ищет .env в текущей директории и вверх по дереву (до корня).
// Вызывать при старте приложения до чтения переменных окружения.
func LoadEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for {
		path := filepath.Join(dir, ".env")
		if f, err := os.Stat(path); err == nil && !f.IsDir() {
			_ = godotenv.Load(path)
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

// Env возвращает типичные переменные окружения приложения.
// LoadEnv() должен быть вызван до первого вызова Env.
func Env() *EnvConfig {
	return &EnvConfig{
		Port:     getEnv("PORT", "8080"),
		RedisURL: os.Getenv("REDIS_URL"), // пусто = Redis не используется
	}
}

type EnvConfig struct {
	Port     string
	RedisURL string
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
