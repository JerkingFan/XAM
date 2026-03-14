package websocket

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/supabase-community/supabase-go"
)

// Message — сообщение для рассылки по WebSocket.
type Message struct {
	ChatID    string    `json:"chat_id"`
	SenderID  string    `json:"sender_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (m *Message) ToJSON() []byte {
	b, _ := json.Marshal(m)
	return b
}

type Client struct {
	Hub     *Hub
	Conn    *websocket.Conn
	Send    chan []byte
	UserID  string
	ChatIDs map[string]bool // чаты, на которые подписан клиент
}

type Hub struct {
	Clients       map[*Client]bool
	Register      chan *Client
	Unregister    chan *Client
	Broadcast     chan *Message
	ValidateToken func(token string) (userID string, err error)
	Supabase      *supabase.Client
	mu            sync.Mutex
}

func NewHub(validateToken func(string) (string, error), sb *supabase.Client) *Hub {
	return &Hub{
		Clients:       make(map[*Client]bool),
		Register:      make(chan *Client),
		Unregister:    make(chan *Client),
		Broadcast:     make(chan *Message),
		ValidateToken: validateToken,
		Supabase:      sb,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client] = true
			h.mu.Unlock()
		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)
			}
			h.mu.Unlock()
		case message := <-h.Broadcast:
			h.mu.Lock()
			for client := range h.Clients {
				if client.ChatIDs[message.ChatID] {
					select {
					case client.Send <- message.ToJSON():
					default:
						close(client.Send)
						delete(h.Clients, client)
					}
				}
			}
			h.mu.Unlock()
		}
	}
}
