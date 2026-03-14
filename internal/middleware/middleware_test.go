package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockValidator struct {
	userID string
	err   error
}

func (m *mockValidator) ValidateToken(ctx context.Context, token string) (string, error) {
	return m.userID, m.err
}

func TestUserID(t *testing.T) {
	ctx := context.Background()
	if UserID(ctx) != "" {
		t.Error("empty context should return empty UserID")
	}
	ctx2 := context.WithValue(ctx, UserIDKey, "user-123")
	if UserID(ctx2) != "user-123" {
		t.Errorf("UserID: got %q", UserID(ctx2))
	}
	ctx3 := context.WithValue(ctx, UserIDKey, 42)
	if UserID(ctx3) != "" {
		t.Error("non-string value should return empty")
	}
}

func TestRequireAuth_NoHeader(t *testing.T) {
	mock := &mockValidator{}
	h := RequireAuth(mock)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next should not be called")
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
	if rec.Body.String() != "missing authorization\n" {
		t.Errorf("body: %q", rec.Body.String())
	}
}

func TestRequireAuth_BadPrefix(t *testing.T) {
	mock := &mockValidator{}
	h := RequireAuth(mock)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next should not be called")
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Basic foo")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestRequireAuth_InvalidToken(t *testing.T) {
	mock := &mockValidator{err: errors.New("invalid")}
	h := RequireAuth(mock)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next should not be called")
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer some-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestRequireAuth_Success(t *testing.T) {
	mock := &mockValidator{userID: "user-1"}
	nextCalled := false
	h := RequireAuth(mock)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		if UserID(r.Context()) != "user-1" {
			t.Errorf("UserID in context: got %q", UserID(r.Context()))
		}
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d", rec.Code)
	}
	if !nextCalled {
		t.Error("next handler should be called")
	}
}

func TestCORS(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := CORS(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Error("CORS should set Allow-Origin")
	}

	reqOpt := httptest.NewRequest(http.MethodOptions, "/", nil)
	recOpt := httptest.NewRecorder()
	h.ServeHTTP(recOpt, reqOpt)
	if recOpt.Code != http.StatusNoContent {
		t.Errorf("OPTIONS: got status %d", recOpt.Code)
	}
}
