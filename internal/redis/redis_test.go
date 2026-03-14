package redis

import (
	"context"
	"testing"
)

func TestNew_EmptyURL(t *testing.T) {
	ctx := context.Background()
	c, err := New(ctx, "")
	if err != nil {
		t.Fatalf("New(empty): err=%v", err)
	}
	if c != nil {
		t.Fatal("New(empty) should return nil client")
	}
}

func TestNew_InvalidURL(t *testing.T) {
	ctx := context.Background()
	_, err := New(ctx, "://bad")
	if err == nil {
		t.Fatal("New(invalid URL) should return error")
	}
}

func TestClient_NilNoOp(t *testing.T) {
	var c *Client
	if c.Close() != nil {
		t.Error("nil Close should return nil")
	}
	ctx := context.Background()
	if c.Ping(ctx) != nil {
		t.Error("nil Ping should return nil")
	}
	if c.Client() != nil {
		t.Error("nil Client() should return nil")
	}
}

func TestClient_ClosePingClient_NilInner(t *testing.T) {
	c := &Client{}
	if c.Close() != nil {
		t.Error("Close with nil client should return nil")
	}
	if c.Ping(context.Background()) != nil {
		t.Error("Ping with nil client should return nil")
	}
	if c.Client() != nil {
		t.Error("Client() with nil client should return nil")
	}
}
