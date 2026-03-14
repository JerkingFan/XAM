package supabase

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"github.com/supabase-community/supabase-go"
)

// LoadEnv ищет .env в текущей директории и в родительских (до корня диска).
// Так .env подхватится из корня проекта при запуске из cmd/server или любой подпапки.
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

func NewClient() (*supabase.Client, error) {
	LoadEnv()

	supabaseUrl := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_ANON_KEY") // для клиентских операций
	if supabaseUrl == "" || supabaseKey == "" {
		return nil, fmt.Errorf("SUPABASE_URL and SUPABASE_ANON_KEY must be set (in .env or environment)")
	}

	client, err := supabase.NewClient(supabaseUrl, supabaseKey, &supabase.ClientOptions{})
	if err != nil {
		return nil, fmt.Errorf("cannot initialize client: %w", err)
	}

	return client, nil
}

// Для административных операций (создание пользователей, bypass RLS)
func NewAdminClient() (*supabase.Client, error) {
	LoadEnv()

	supabaseUrl := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_SERVICE_KEY") // service role key
	if supabaseUrl == "" || supabaseKey == "" {
		return nil, fmt.Errorf("SUPABASE_URL and SUPABASE_SERVICE_KEY must be set (in .env or environment)")
	}

	client, err := supabase.NewClient(supabaseUrl, supabaseKey, &supabase.ClientOptions{})
	if err != nil {
		return nil, fmt.Errorf("cannot initialize admin client: %w", err)
	}

	return client, nil
}
