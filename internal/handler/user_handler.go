package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/supabase-community/supabase-go"

	"xam/internal/middleware"
)

// Profile — публичные данные пользователя для поиска (таблица profiles в Supabase).
type Profile struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

type UserHandler struct {
	supabase *supabase.Client
}

func NewUserHandler(sb *supabase.Client) *UserHandler {
	return &UserHandler{supabase: sb}
}

// GetMe возвращает профиль текущего пользователя (GET /users/me). Нужен для проверки "я в поиске?"
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	data, _, err := h.supabase.From("profiles").
		Select("id,email,display_name", "", false).
		Eq("id", userID).
		Limit(1, "").
		Execute()
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "profile not found", "message": err.Error()})
		return
	}

	var list []Profile
	_ = json.Unmarshal(data, &list)
	if len(list) == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "profile not found"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list[0])
}

// UpsertMe создаёт или обновляет профиль текущего пользователя (чтобы он появлялся в поиске).
// POST /users/me, body: { "email": "...", "display_name": "..." }
func (h *UserHandler) UpsertMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	row := map[string]interface{}{
		"id": userID,
	}
	if body.Email != "" {
		row["email"] = body.Email
	}
	if body.DisplayName != "" {
		row["display_name"] = body.DisplayName
	}
	if len(row) <= 1 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Profile{ID: userID, Email: body.Email, DisplayName: body.DisplayName})
		return
	}

	// Upsert: Insert с onConflict. Если RLS блокирует — нужна политика для service_role (00_fix_rls_service_role.sql).
	_, _, err := h.supabase.From("profiles").Insert(row, true, "id", "", "").Execute()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error":   "failed to save profile",
			"message": err.Error(),
			"hint":    "1) В Supabase SQL Editor выполни целиком 00_fix_rls_service_role.sql. 2) В .env должен быть SUPABASE_SERVICE_KEY = service_role (secret из Project Settings → API), не anon.",
		})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Profile{ID: userID, Email: body.Email, DisplayName: body.DisplayName})
}

// SearchUsers возвращает пользователей из таблицы profiles по подстроке в display_name или email.
// GET /users/search?q=...
func (h *UserHandler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	if middleware.UserID(r.Context()) == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	seen := make(map[string]bool)
	var list []Profile

	if q == "" {
		// Пустой запрос — вернуть всех (лимит 50), чтобы пользователь видел, кто есть в системе
		data, _, err := h.supabase.From("profiles").
			Select("id,email,display_name", "", false).
			Limit(50, "").
			Execute()
		if err == nil && len(data) > 0 {
			_ = json.Unmarshal(data, &list)
		}
	} else {
		pattern := "%" + q + "%"
		// Поиск по display_name
		data1, _, _ := h.supabase.From("profiles").
			Select("id,email,display_name", "", false).
			Ilike("display_name", pattern).
			Limit(20, "").
			Execute()
		var list1 []Profile
		_ = json.Unmarshal(data1, &list1)
		for _, p := range list1 {
			if p.ID != "" && !seen[p.ID] {
				seen[p.ID] = true
				list = append(list, p)
			}
		}
		// Поиск по email
		data2, _, _ := h.supabase.From("profiles").
			Select("id,email,display_name", "", false).
			Ilike("email", pattern).
			Limit(20, "").
			Execute()
		var list2 []Profile
		_ = json.Unmarshal(data2, &list2)
		for _, p := range list2 {
			if p.ID != "" && !seen[p.ID] {
				seen[p.ID] = true
				list = append(list, p)
			}
		}
	}

	if list == nil {
		list = []Profile{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}
