package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"xam/internal/middleware"
)

func TestChatHandler_ListChats_Unauthorized(t *testing.T) {
	h := NewChatHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/chats", nil)
	rec := httptest.NewRecorder()
	h.ListChats(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestChatHandler_CreateChat_Unauthorized(t *testing.T) {
	h := NewChatHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/chats", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.CreateChat(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestChatHandler_CreateChat_InvalidJSON(t *testing.T) {
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-1")
	h := NewChatHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/chats", bytes.NewReader([]byte("{")))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	h.CreateChat(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", rec.Code)
	}
}
