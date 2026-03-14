package websocket

import (
	"log"
	"time"

	"github.com/google/uuid"
)

func (c *Client) readPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()
	for {
		var msg struct {
			Type    string `json:"type"` // "message", "subscribe", "unsubscribe"
			ChatID  string `json:"chat_id"`
			Content string `json:"content"`
		}
		err := c.Conn.ReadJSON(&msg)
		if err != nil {
			break
		}

		switch msg.Type {
		case "subscribe":
			// подписка на чат
			c.ChatIDs[msg.ChatID] = true
		case "unsubscribe":
			delete(c.ChatIDs, msg.ChatID)
		case "message":
			// Сохраняем сообщение в БД и рассылаем
			go c.handleNewMessage(msg.ChatID, msg.Content)
		}
	}
}

func (c *Client) handleNewMessage(chatID, content string) {
	if c.Hub.Supabase == nil {
		return
	}
	createdAt := time.Now()
	row := map[string]interface{}{
		"id":         uuid.New().String(),
		"chat_id":    chatID,
		"sender_id":  c.UserID,
		"content":    content,
		"type":       "text",
		"created_at": createdAt,
		"updated_at": createdAt,
	}
	_, _, err := c.Hub.Supabase.From("messages").Insert(row, false, "", "", "").Execute()
	if err != nil {
		log.Println("failed to save message:", err)
		return
	}
	c.Hub.Broadcast <- &Message{
		ChatID:    chatID,
		SenderID:  c.UserID,
		Content:   content,
		CreatedAt: createdAt,
	}
}