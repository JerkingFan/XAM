package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/supabase-community/postgrest-go"
	"github.com/supabase-community/supabase-go"

	"xam/internal/domain"
	"xam/internal/middleware"
)

type ChatHandler struct {
	supabase *supabase.Client
}

func NewChatHandler(sb *supabase.Client) *ChatHandler {
	return &ChatHandler{supabase: sb}
}

// participantRow — строка из chat_participants.
type participantRow struct {
	ChatID string `json:"chat_id"`
}

func (h *ChatHandler) ListChats(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Получаем chat_id участников пользователя
	data, _, err := h.supabase.From("chat_participants").
		Select("chat_id", "", false).
		Eq("user_id", userID).
		Execute()
	if err != nil {
		http.Error(w, "failed to fetch chats", http.StatusInternalServerError)
		return
	}

	var rows []participantRow
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		json.NewEncoder(w).Encode([]domain.Chat{})
		return
	}

	chatIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.ChatID != "" {
			chatIDs = append(chatIDs, row.ChatID)
		}
	}
	if len(chatIDs) == 0 {
		json.NewEncoder(w).Encode([]domain.Chat{})
		return
	}

	// Загружаем чаты по id, по убыванию updated_at
	chatsData, _, err := h.supabase.From("chats").
		Select("*", "", false).
		In("id", chatIDs).
		Order("updated_at", &postgrest.OrderOpts{Ascending: false}).
		Execute()
	if err != nil {
		http.Error(w, "failed to fetch chats", http.StatusInternalServerError)
		return
	}

	var chats []domain.Chat
	if err := json.Unmarshal(chatsData, &chats); err != nil {
		http.Error(w, "failed to parse chats", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chats)
}

func (h *ChatHandler) CreateChat(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Name    string   `json:"name"`
		IsGroup bool     `json:"is_group"`
		UserIDs []string `json:"user_ids"` // для группового чата — список участников
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	// Личный чат с одним пользователем: ищем существующий DM
	if !req.IsGroup && len(req.UserIDs) == 1 {
		otherID := req.UserIDs[0]
		if existing := h.findExistingDM(userID, otherID); existing != nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(existing)
			return
		}
	}

	// Создаём запись в таблице chats
	chat := map[string]interface{}{
		"name":       req.Name,
		"is_group":   req.IsGroup,
		"created_by": userID,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	}

	data, _, err := h.supabase.From("chats").Insert(chat, false, "", "representation", "").Execute()
	if err != nil {
		http.Error(w, "create chat: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var createdChats []domain.Chat
	if len(data) > 0 {
		_ = json.Unmarshal(data, &createdChats)
	}
	if len(createdChats) == 0 {
		var single domain.Chat
		if json.Unmarshal(data, &single) == nil && single.ID != "" {
			createdChats = []domain.Chat{single}
		}
	}
	if len(createdChats) == 0 {
		http.Error(w, "no chat returned (tables + RLS: run 00_fix_rls_service_role.sql in Supabase)", http.StatusInternalServerError)
		return
	}
	chatID := createdChats[0].ID

	// Добавляем создателя как участника
	_, _, err = h.supabase.From("chat_participants").Insert(map[string]interface{}{
		"chat_id": chatID,
		"user_id": userID,
	}, false, "", "", "").Execute()
	if err != nil {
		// логируем ошибку, но не прерываем
	}

	// Добавляем остальных участников (если есть)
	for _, uid := range req.UserIDs {
		_, _, _ = h.supabase.From("chat_participants").Insert(map[string]interface{}{
			"chat_id": chatID,
			"user_id": uid,
		}, false, "", "", "").Execute()
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdChats[0])
}

// findExistingDM ищет личный чат между userID и otherID. Возвращает nil, если не найден.
func (h *ChatHandler) findExistingDM(userID, otherID string) *domain.Chat {
	// Чаты, где я участник
	data, _, err := h.supabase.From("chat_participants").
		Select("chat_id", "", false).
		Eq("user_id", userID).
		Execute()
	if err != nil || len(data) == 0 || string(data) == "[]" {
		return nil
	}
	var rows []participantRow
	if json.Unmarshal(data, &rows) != nil || len(rows) == 0 {
		return nil
	}
	chatIDs := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.ChatID != "" {
			chatIDs = append(chatIDs, r.ChatID)
		}
	}
	if len(chatIDs) == 0 {
		return nil
	}
	// Только личные (не группы)
	chatsData, _, err := h.supabase.From("chats").
		Select("*", "", false).
		In("id", chatIDs).
		Eq("is_group", "false").
		Execute()
	if err != nil || len(chatsData) == 0 {
		return nil
	}
	var chats []domain.Chat
	if json.Unmarshal(chatsData, &chats) != nil {
		return nil
	}
	for _, c := range chats {
		// Участников должно быть ровно 2: я и other
		partData, _, err := h.supabase.From("chat_participants").
			Select("user_id", "", false).
			Eq("chat_id", c.ID).
			Execute()
		if err != nil {
			continue
		}
		var partRows []struct {
			UserID string `json:"user_id"`
		}
		if json.Unmarshal(partData, &partRows) != nil || len(partRows) != 2 {
			continue
		}
		hasMe, hasOther := false, false
		for _, p := range partRows {
			if p.UserID == userID {
				hasMe = true
			}
			if p.UserID == otherID {
				hasOther = true
			}
		}
		if hasMe && hasOther {
			return &c
		}
	}
	return nil
}