package handlers

import (
	"encoding/json"
	"net/http"
	"online-store/internal/auth"
	"online-store/internal/models"
	"online-store/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

var userRepo *repository.UserRepository

func InitUserRepository(repo *repository.UserRepository) {
	userRepo = repo
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req models.CreateUserRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, `{"error": "Неверный формат данных"}`, http.StatusBadRequest)
		return
	}

	// Проверяем, есть ли уже пользователь с таким email
	existingUser, _ := userRepo.GetUserByEmail(req.Email)
	if existingUser != nil {
		http.Error(w, `{"error": "Пользователь с таким email уже существует"}`, http.StatusConflict)
		return
	}

	// Создаем пользователя
	id, err := userRepo.CreateUser(&req)
	if err != nil {
		http.Error(w, `{"error": "Ошибка при создании пользователя: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"message": "Пользователь успешно зарегистрирован",
		"user_id": id,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req models.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, `{"error": "Неверный формат данных"}`, http.StatusBadRequest)
		return
	}

	// Ищем пользователя
	user, err := userRepo.GetUserByEmail(req.Email)
	if err != nil || user == nil {
		http.Error(w, `{"error": "Неверный email или пароль"}`, http.StatusUnauthorized)
		return
	}

	// Проверяем пароль
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		http.Error(w, `{"error": "Неверный email или пароль"}`, http.StatusUnauthorized)
		return
	}

	// Генерируем JWT токен
	token, err := auth.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		http.Error(w, `{"error": "Ошибка при создании токена"}`, http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"message": "Успешный вход",
		"token":   token,
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"role":  user.Role,
			"name":  user.FirstName + " " + user.LastName,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// В случае JWT logout обычно делается на клиенте (удаление токена)
	// Но мы можем добавить blacklist токенов при необходимости
	response := map[string]string{
		"message": "Успешный выход",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
