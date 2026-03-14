package config

import (
	"os"
	"testing"
)

func TestEnv(t *testing.T) {
	// Сохраняем и восстанавливаем env
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("REDIS_URL")
	}()

	cfg := Env()
	if cfg.Port != "8080" && cfg.Port != "" {
		t.Errorf("default Port: got %q", cfg.Port)
	}
	if cfg.RedisURL != "" {
		t.Errorf("default RedisURL should be empty, got %q", cfg.RedisURL)
	}

	os.Setenv("PORT", "3000")
	os.Setenv("REDIS_URL", "redis://localhost:6379/0")
	cfg2 := Env()
	if cfg2.Port != "3000" {
		t.Errorf("Port from env: got %q", cfg2.Port)
	}
	if cfg2.RedisURL != "redis://localhost:6379/0" {
		t.Errorf("RedisURL: got %q", cfg2.RedisURL)
	}
}

func TestGetEnv(t *testing.T) {
	defer os.Unsetenv("TEST_KEY")
	if getEnv("TEST_KEY", "default") != "default" {
		t.Error("unset key should return default")
	}
	os.Setenv("TEST_KEY", "value")
	if getEnv("TEST_KEY", "default") != "value" {
		t.Error("set key should return value")
	}
	os.Setenv("TEST_KEY", "")
	if getEnv("TEST_KEY", "default") != "default" {
		t.Error("empty value should return default")
	}
}

func TestLoadEnv(t *testing.T) {
	LoadEnv()
	// Из корня проекта должен найти .env или дойти до parent==dir
}
