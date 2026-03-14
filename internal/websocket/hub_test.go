package websocket

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMessage_ToJSON(t *testing.T) {
	m := &Message{ChatID: "c1", SenderID: "u1", Content: "hi"}
	b := m.ToJSON()
	if len(b) == 0 {
		t.Fatal("ToJSON returned empty")
	}
	var decoded Message
	if json.Unmarshal(b, &decoded) != nil {
		t.Fatal("unmarshal")
	}
	if decoded.ChatID != "c1" || decoded.Content != "hi" {
		t.Errorf("decoded: %+v", decoded)
	}
}

func TestNewHub(t *testing.T) {
	hub := NewHub(nil, nil)
	if hub.Clients == nil || hub.Register == nil || hub.Unregister == nil || hub.Broadcast == nil {
		t.Error("Hub channels/map should be initialized")
	}
}

func TestHub_Run_RegisterUnregister(t *testing.T) {
	hub := NewHub(func(token string) (string, error) { return "u1", nil }, nil)
	go hub.Run()
	// Run() не завершается — не закрываем каналы

	client := &Client{Hub: hub, UserID: "u1", ChatIDs: make(map[string]bool), Send: make(chan []byte, 1)}
	hub.Register <- client
	time.Sleep(30 * time.Millisecond)
	hub.mu.Lock()
	_, ok := hub.Clients[client]
	hub.mu.Unlock()
	if !ok {
		t.Error("client should be registered")
	}

	hub.Unregister <- client
	time.Sleep(30 * time.Millisecond)
	hub.mu.Lock()
	_, ok = hub.Clients[client]
	hub.mu.Unlock()
	if ok {
		t.Error("client should be unregistered")
	}
}

func TestHub_Run_Broadcast(t *testing.T) {
	hub := NewHub(nil, nil)
	go hub.Run()

	msg := &Message{ChatID: "chat1", SenderID: "u1", Content: "hello"}
	client := &Client{Hub: hub, Send: make(chan []byte, 2), ChatIDs: map[string]bool{"chat1": true}}
	hub.Register <- client
	time.Sleep(20 * time.Millisecond)
	hub.Broadcast <- msg
	select {
	case b := <-client.Send:
		if len(b) == 0 {
			t.Error("expected message in Send")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("timeout waiting for broadcast")
	}
}

func TestHub_ServeWS_MissingToken(t *testing.T) {
	hub := NewHub(nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/ws", nil)
	rec := httptest.NewRecorder()
	hub.ServeWS(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
	if rec.Body.String() != "missing token\n" {
		t.Errorf("body: %q", rec.Body.String())
	}
}

func TestHub_ServeWS_InvalidToken(t *testing.T) {
	hub := NewHub(func(token string) (string, error) { return "", errors.New("invalid") }, nil)
	req := httptest.NewRequest(http.MethodGet, "/ws?token=bad", nil)
	rec := httptest.NewRecorder()
	hub.ServeWS(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d", rec.Code)
	}
	if rec.Body.String() != "invalid token\n" {
		t.Errorf("body: %q", rec.Body.String())
	}
}
