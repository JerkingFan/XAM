package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockAuthService struct {
	registerErr error
	loginResp   struct {
		access, refresh, userID, email string
		err                             error
	}
}

func (m *mockAuthService) Register(ctx context.Context, email, password string) error {
	return m.registerErr
}

func (m *mockAuthService) Login(ctx context.Context, email, password string) (accessToken, refreshToken, userID, userEmail string, err error) {
	return m.loginResp.access, m.loginResp.refresh, m.loginResp.userID, m.loginResp.email, m.loginResp.err
}

func mustJSON(body interface{}) io.Reader {
	b, _ := json.Marshal(body)
	return bytes.NewReader(b)
}

func TestAuthHandler_Register_InvalidJSON(t *testing.T) {
	mock := &mockAuthService{}
	h := NewAuthHandler(mock)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", nil)
	req.Body = http.NoBody
	rec := httptest.NewRecorder()
	h.Register(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestAuthHandler_Register_ServiceError(t *testing.T) {
	mock := &mockAuthService{registerErr: errors.New("email taken")}
	h := NewAuthHandler(mock)
	body := map[string]string{"email": "u@x.y", "password": "123456"}
	req := httptest.NewRequest(http.MethodPost, "/auth/register", mustJSON(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.Register(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestAuthHandler_Register_Success(t *testing.T) {
	mock := &mockAuthService{}
	h := NewAuthHandler(mock)
	body := map[string]string{"email": "u@x.y", "password": "123456"}
	req := httptest.NewRequest(http.MethodPost, "/auth/register", mustJSON(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.Register(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestAuthHandler_Login_InvalidJSON(t *testing.T) {
	mock := &mockAuthService{}
	h := NewAuthHandler(mock)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.Body = http.NoBody
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestAuthHandler_Login_ServiceError(t *testing.T) {
	mock := &mockAuthService{loginResp: struct {
		access, refresh, userID, email string
		err                             error
	}{err: errors.New("invalid credentials")}}
	h := NewAuthHandler(mock)
	body := map[string]string{"email": "u@x.y", "password": "123456"}
	req := httptest.NewRequest(http.MethodPost, "/auth/login", mustJSON(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
}

func TestAuthHandler_Login_Success(t *testing.T) {
	mock := &mockAuthService{loginResp: struct {
		access, refresh, userID, email string
		err                             error
	}{"at", "rt", "uid", "u@x.y", nil}}
	h := NewAuthHandler(mock)
	body := map[string]string{"email": "u@x.y", "password": "123456"}
	req := httptest.NewRequest(http.MethodPost, "/auth/login", mustJSON(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d", rec.Code)
	}
	var out map[string]string
	if json.NewDecoder(rec.Body).Decode(&out) != nil {
		t.Fatal("decode response")
	}
	if out["user_id"] != "uid" || out["email"] != "u@x.y" {
		t.Errorf("response: %v", out)
	}
}

