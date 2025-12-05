package handlers

import (
	"encoding/json"
	"net/http"
	"online-store/internal/middleware"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем пользователя из контекста
	userInfo := middleware.GetUserFromContext(r)
	if userInfo == nil {
		http.Error(w, `{"error": "Пользователь не найден"}`, http.StatusUnauthorized)
		return
	}

	response := map[string]interface{}{
		"message": "Профиль пользователя",
		"user":    userInfo,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func AdminDashboardHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"message": "Админ панель",
		"data":    "Секретные данные только для админов",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
