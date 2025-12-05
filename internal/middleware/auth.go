package middleware

import (
	"context"
	"net/http"
	"online-store/internal/auth"
	"strings"
)

// Ключ для хранения данных пользователя в контексте
type contextKey string

const UserContextKey = contextKey("user")

// UserInfo содержит информацию о пользователе из токена
type UserInfo struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Получаем токен из заголовка Authorization
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			// Если это не API запрос, пропускаем (для веб-страниц)
			if !strings.Contains(r.Header.Get("Accept"), "application/json") {
				next.ServeHTTP(w, r)
				return
			}
			http.Error(w, `{"error": "Требуется авторизация"}`, http.StatusUnauthorized)
			return
		}

		// Проверяем формат "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, `{"error": "Неверный формат токена. Используйте: Bearer <token>"}`, http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		// Валидируем токен
		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, `{"error": "Недействительный токен: `+err.Error()+`"}`, http.StatusUnauthorized)
			return
		}

		// Создаем UserInfo из claims
		userInfo := &UserInfo{
			UserID: claims.UserID,
			Email:  claims.Email,
			Role:   claims.Role,
		}

		// Добавляем информацию о пользователе в контекст запроса
		ctx := context.WithValue(r.Context(), UserContextKey, userInfo)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Получаем пользователя из контекста
		userInfo, ok := r.Context().Value(UserContextKey).(*UserInfo)
		if !ok || userInfo == nil {
			http.Error(w, `{"error": "Требуется авторизация"}`, http.StatusUnauthorized)
			return
		}

		// Проверяем роль admin
		if userInfo.Role != "admin" {
			http.Error(w, `{"error": "Недостаточно прав. Требуется роль admin"}`, http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Helper функция для получения UserInfo из контекста
func GetUserFromContext(r *http.Request) *UserInfo {
	userInfo, ok := r.Context().Value(UserContextKey).(*UserInfo)
	if !ok {
		return nil
	}
	return userInfo
}
