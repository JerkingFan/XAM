// Точка входа сервера мессенджера.
// Пока — заглушка: раздача статики и шаблонов будет добавлена позже.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"xam/internal/auth"
	"xam/internal/config"
	"xam/internal/handler"
	authmw "xam/internal/middleware"
	"xam/internal/redis"
	"xam/internal/supabase"
	"xam/internal/websocket"
)

func main() {
	// 1. Конфиг: .env из корня проекта, порт и опциональный Redis
	config.LoadEnv()
	cfg := config.Env()
	port := cfg.Port

	// 2. Redis (опционально: если REDIS_URL не задан — работаем без Redis)
	ctx := context.Background()
	rd, err := redis.New(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatalf("Redis: %v (убери REDIS_URL из .env или подними Redis)", err)
	}
	if rd != nil {
		defer rd.Close()
	}

	// 3. Клиенты Supabase: anon — для Auth; service_role — для БД (обходит RLS)
	sb, err := supabase.NewClient()
	if err != nil {
		log.Fatalf("Failed to create Supabase client: %v", err)
	}
	sbAdmin, err := supabase.NewAdminClient()
	if err != nil {
		log.Fatalf("Failed to create Supabase admin client (need SUPABASE_SERVICE_KEY): %v", err)
	}

	// 4. Сервис аутентификации, WebSocket Hub и HTTP-обработчики
	authService := auth.NewService(sb)
	authHandler := handler.NewAuthHandler(authService)
	chatHandler := handler.NewChatHandler(sbAdmin)
	messageHandler := handler.NewMessageHandler(sbAdmin)
	userHandler := handler.NewUserHandler(sbAdmin)
	validateToken := func(token string) (string, error) {
		return authService.ValidateToken(context.Background(), token)
	}
	wsHub := websocket.NewHub(validateToken, sbAdmin)
	go wsHub.Run()
	authMW := authmw.RequireAuth(authService)

	// 5. Роутер
	r := chi.NewRouter()
	r.Use(authmw.CORS)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Главная и фронт: ищем папку web (от cwd вверх)
	webRoot := findWebRoot()
	if webRoot != "" {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/templates/index.html", http.StatusFound)
		})
		r.Handle("/static/*", http.StripPrefix("/static", http.FileServer(http.Dir(filepath.Join(webRoot, "static")))))
		r.Handle("/templates/*", http.StripPrefix("/templates", http.FileServer(http.Dir(filepath.Join(webRoot, "templates")))))
		log.Printf("Serving frontend from %s", webRoot)
	} else {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Write([]byte("XAM Messenger API\n\nPOST /auth/register — регистрация\nPOST /auth/login — вход\n"))
		})
	}

	// API аутентификации
	r.Post("/auth/register", authHandler.Register)
	r.Post("/auth/login", authHandler.Login)
	r.Get("/ws", wsHub.ServeWS)

	// API чатов и сообщений (требуют Authorization: Bearer <token>)
	r.Route("/chats", func(r chi.Router) {
		r.Use(authMW)
		r.Get("/", chatHandler.ListChats)
		r.Post("/", chatHandler.CreateChat)
		r.Get("/{chatID}/messages", messageHandler.GetMessages)
	})
	r.Route("/users", func(r chi.Router) {
		r.Use(authMW)
		r.Get("/me", userHandler.GetMe)
		r.Get("/search", userHandler.SearchUsers)
		r.Post("/me", userHandler.UpsertMe)
		r.Put("/me", userHandler.UpsertMe)
	})

	// 6. Создаём HTTP-сервер
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 7. Запускаем сервер в горутине, чтобы не блокировать обработку сигналов
	go func() {
		log.Printf("Server starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// 8. Graceful shutdown: ждём сигнал завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// findWebRoot ищет папку web, поднимаясь от текущей директории вверх.
func findWebRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		webDir := filepath.Join(dir, "web")
		if f, err := os.Stat(webDir); err == nil && f.IsDir() {
			return webDir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
