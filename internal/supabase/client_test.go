package supabase

import (
	"os"
	"testing"
)

func TestNewClient_MissingEnv(t *testing.T) {
	// Запускаем из директории без .env, чтобы LoadEnv не подставил переменные
	orig, _ := os.Getwd()
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(orig) }()

	os.Unsetenv("SUPABASE_URL")
	os.Unsetenv("SUPABASE_ANON_KEY")
	_, err := NewClient()
	if err == nil {
		t.Fatal("expected error when env missing")
	}
}

func TestNewAdminClient_MissingEnv(t *testing.T) {
	orig, _ := os.Getwd()
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(orig) }()

	os.Unsetenv("SUPABASE_URL")
	os.Unsetenv("SUPABASE_SERVICE_KEY")
	_, err := NewAdminClient()
	if err == nil {
		t.Fatal("expected error when env missing")
	}
}

func TestLoadEnv(t *testing.T) {
	LoadEnv()
}
