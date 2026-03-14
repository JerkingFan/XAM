package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"xam/internal/middleware"
)

func TestUserHandler_GetMe_Unauthorized(t *testing.T) {
	h := NewUserHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	rec := httptest.NewRecorder()
	h.GetMe(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestUserHandler_UpsertMe_Unauthorized(t *testing.T) {
	h := NewUserHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/users/me", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()
	h.UpsertMe(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestUserHandler_UpsertMe_MethodNotAllowed(t *testing.T) {
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-1")
	h := NewUserHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	h.UpsertMe(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestUserHandler_UpsertMe_EmptyBody_ReturnsProfile(t *testing.T) {
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-1")
	h := NewUserHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/users/me", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	h.UpsertMe(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d", rec.Code)
	}
	var p Profile
	if json.NewDecoder(rec.Body).Decode(&p) != nil {
		t.Fatal("decode")
	}
	if p.ID != "user-1" {
		t.Errorf("profile id: got %q", p.ID)
	}
}

func TestUserHandler_SearchUsers_Unauthorized(t *testing.T) {
	h := NewUserHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/users/search", nil)
	rec := httptest.NewRecorder()
	h.SearchUsers(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
}
