package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/supabase-community/postgrest-go"
	"github.com/supabase-community/supabase-go"

	"xam/internal/domain"
)

type MessageHandler struct {
	supabase *supabase.Client
}

func NewMessageHandler(sb *supabase.Client) *MessageHandler {
	return &MessageHandler{supabase: sb}
}

func (h *MessageHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	chatID := chi.URLParam(r, "chatID")
	limit := 50
	var messages []domain.Message

	data, _, err := h.supabase.From("messages").
		Select("*", "", false).
		Eq("chat_id", chatID).
		Order("created_at", &postgrest.OrderOpts{Ascending: false}).
		Limit(limit, "").
		Execute()
	if err != nil {
		http.Error(w, "failed to fetch messages", http.StatusInternalServerError)
		return
	}
	_ = json.Unmarshal(data, &messages)
	_ = json.NewEncoder(w).Encode(messages)
}