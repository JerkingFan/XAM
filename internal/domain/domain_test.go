package domain

import (
	"testing"
	"time"
)

func TestChat_Struct(t *testing.T) {
	c := Chat{
		ID: "id", Name: "name", IsGroup: false,
		CreatedBy: "u1", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if c.ID != "id" || c.Name != "name" {
		t.Error("Chat fields")
	}
}

func TestMessage_Struct(t *testing.T) {
	m := Message{ID: "m1", ChatID: "c1", SenderID: "u1", Content: "hi", Type: "text"}
	if m.Content != "hi" {
		t.Error("Message fields")
	}
}
