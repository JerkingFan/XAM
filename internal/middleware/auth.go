package middleware

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const UserIDKey contextKey = "user_id"

// TokenValidator проверяет токен и возвращает user_id (для тестов и продакшена).
type TokenValidator interface {
	ValidateToken(ctx context.Context, accessToken string) (userID string, err error)
}

// UserID извлекает user_id из контекста (после RequireAuth).
func UserID(ctx context.Context) string {
	v := ctx.Value(UserIDKey)
	if v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

// RequireAuth возвращает middleware, которое проверяет Bearer-токен и кладёт user_id в контекст.
func RequireAuth(v TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				http.Error(w, "missing authorization", http.StatusUnauthorized)
				return
			}
			const prefix = "Bearer "
			if !strings.HasPrefix(header, prefix) {
				http.Error(w, "invalid authorization", http.StatusUnauthorized)
				return
			}
			token := strings.TrimSpace(header[len(prefix):])
			userID, err := v.ValidateToken(r.Context(), token)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
