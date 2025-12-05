package handlers

import (
	"encoding/json"
	"net/http"
	"online-store/internal/database"
	"online-store/internal/models"
	"online-store/internal/repository"
	"strconv"

	"github.com/gorilla/mux"
)

// InitUserRepositoryForAdmin инициализирует репозиторий для админки
func InitUserRepositoryForAdmin(repo *repository.UserRepository) {
	userRepo = repo
}

// AdminGetUsersHandler - получение всех пользователей
func AdminGetUsersHandler(w http.ResponseWriter, r *http.Request) {
	// Используем репозиторий или прямой запрос к БД
	users, err := getAllUsers()
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"users":   users,
	})
}

// getAllUsers получает всех пользователей из БД
func getAllUsers() ([]models.User, error) {
	db := database.GetDB()

	query := `
		SELECT id, email, first_name, last_name, phone, role,
			   created_at, updated_at
		FROM users
		ORDER BY created_at DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID, &user.Email, &user.FirstName, &user.LastName,
			&user.Phone, &user.Role, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

// AdminCreateUserHandler - создание пользователя
func AdminCreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone"`
		Role      string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Неверный формат данных: `+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	// Валидация
	if req.Email == "" {
		http.Error(w, `{"error": "Email обязателен"}`, http.StatusBadRequest)
		return
	}

	if req.Password == "" {
		http.Error(w, `{"error": "Пароль обязателен"}`, http.StatusBadRequest)
		return
	}

	if req.Role == "" {
		req.Role = "user"
	}

	// Используем репозиторий для создания пользователя
	userReq := &models.CreateUserRequest{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
	}

	id, err := userRepo.CreateUser(userReq)
	if err != nil {
		http.Error(w, `{"error": "Ошибка создания пользователя: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	// Если роль не user, обновляем
	if req.Role != "user" {
		db := database.GetDB()
		_, err = db.Exec("UPDATE users SET role = $1 WHERE id = $2", req.Role, id)
		if err != nil {
			// Логируем, но не прерываем
			println("Ошибка установки роли:", err.Error())
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Пользователь создан",
		"id":      id,
	})
}

// AdminUpdateUserHandler - обновление пользователя
func AdminUpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, `{"error": "Неверный ID пользователя"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone"`
		Role      string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Неверный формат данных"}`, http.StatusBadRequest)
		return
	}

	db := database.GetDB()

	// Проверяем существование пользователя
	var exists bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", id).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, `{"error": "Пользователь не найден"}`, http.StatusNotFound)
		return
	}

	// Обновляем данные
	query := `
		UPDATE users
		SET email = COALESCE(NULLIF($1, ''), email),
			first_name = COALESCE(NULLIF($2, ''), first_name),
			last_name = COALESCE(NULLIF($3, ''), last_name),
			phone = COALESCE(NULLIF($4, ''), phone),
			role = COALESCE(NULLIF($5, ''), role),
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`

	_, err = db.Exec(query, req.Email, req.FirstName, req.LastName, req.Phone, req.Role, id)
	if err != nil {
		http.Error(w, `{"error": "Ошибка обновления: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Пользователь обновлен",
	})
}

// AdminDeleteUserHandler - удаление пользователя
func AdminDeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, `{"error": "Неверный ID пользователя"}`, http.StatusBadRequest)
		return
	}

	db := database.GetDB()

	// Проверяем, не пытаемся ли удалить последнего админа
	var adminCount int
	err = db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin' AND id != $1", id).Scan(&adminCount)
	if err != nil {
		http.Error(w, `{"error": "Ошибка проверки администраторов"}`, http.StatusInternalServerError)
		return
	}

	if adminCount == 0 {
		http.Error(w, `{"error": "Нельзя удалить последнего администратора"}`, http.StatusBadRequest)
		return
	}

	// Удаляем пользователя
	_, err = db.Exec("DELETE FROM users WHERE id = $1", id)
	if err != nil {
		http.Error(w, `{"error": "Ошибка удаления: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Пользователь удален",
	})
}
