package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"online-store/internal/database"
	"online-store/internal/handlers"
	"online-store/internal/models"
	"online-store/internal/repository"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// Функция для отправки JSON ошибок
func sendJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

func main() {
	// Инициализация базы данных
	err := database.InitDB()
	if err != nil {
		log.Fatal("❌ Не удалось подключиться к БД:", err)
	}
	defer database.GetDB().Close()

	// Создаем репозитории
	userRepo := repository.NewUserRepository(database.GetDB())
	productRepo := repository.NewProductRepository(database.GetDB())
	categoryRepo := repository.NewCategoryRepository(database.GetDB())

	// Инициализируем хендлеры
	handlers.InitUserRepository(userRepo)
	handlers.InitAdminRepositories(productRepo, categoryRepo)

	// Создаем роутер
	r := mux.NewRouter()

	// Добавляем CORS middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Разрешаем запросы из браузера
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			// Обрабатываем preflight запросы
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			// Логируем все запросы для отладки
			log.Printf("[%s] %s", r.Method, r.URL.Path)

			next.ServeHTTP(w, r)
		})
	})

	// Статические файлы
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	// Главная страница
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index.html")
	}).Methods("GET")

	// Админ-панель
	r.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/admin.html")
	})

	// Каталог товаров
	r.HandleFunc("/catalog", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(w, r, "static/catalog.html")
	})

	// Корзина
	r.HandleFunc("/cart", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(w, r, "static/cart.html")
	})

	// Страница входа
	r.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(w, r, "static/login.html")
	})

	// Страница регистрации
	r.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(w, r, "static/register.html")
	})

	// Категория - Футболки
	r.HandleFunc("/category/t-shirts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(w, r, "static/category_t-shirts.html")
	})

	// Категория - Мягкие игрушки
	r.HandleFunc("/category/plush-toys", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(w, r, "static/category_plush-toys.html")
	})

	// Категория - Брелки
	r.HandleFunc("/category/keychains", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(w, r, "static/category_keychains.html")
	})

	// Категория - Брелки
	r.HandleFunc("/category/books", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(w, r, "static/category_books.html")
	})

	// API маршруты (публичные)
	r.HandleFunc("/api/categories", handlers.CategoriesHandler).Methods("GET")
	r.HandleFunc("/api/register", handlers.RegisterHandler).Methods("POST")
	r.HandleFunc("/api/login", handlers.LoginHandler).Methods("POST")

	// API для продуктов (публичный)
	r.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
		products, err := productRepo.GetAllProducts()
		if err != nil {
			sendJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if len(products) == 0 {
			w.Write([]byte(`{"success": true, "products": []}`))
			return
		}

		type ProductResponse struct {
			ID         int     `json:"id"`
			Name       string  `json:"name"`
			Price      float64 `json:"price"`
			Category   string  `json:"category"`
			CategoryID int     `json:"category_id"`
			Image      string  `json:"image"`
			Slug       string  `json:"slug"`
			Stock      int     `json:"stock"`
			IsActive   bool    `json:"is_active"`
		}

		var response []ProductResponse
		for _, p := range products {
			image := p.MainImageURL
			if image == "" {
				image = "/static/images/placeholder.png"
			}

			response = append(response, ProductResponse{
				ID:         p.ID,
				Name:       p.Name,
				Price:      p.Price,
				Category:   p.CategoryName,
				CategoryID: p.CategoryID,
				Image:      image,
				Slug:       p.Slug,
				Stock:      p.Stock,
				IsActive:   p.IsActive,
			})
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":  true,
			"products": response,
		})
	}).Methods("GET")

	// АДМИНСКИЕ API
	// Товары CRUD
	r.HandleFunc("/api/admin/products", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.Method {
		case "GET":
			products, err := productRepo.GetAllProducts()
			if err != nil {
				sendJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}

			json.NewEncoder(w).Encode(map[string]interface{}{
				"success":  true,
				"products": products,
			})

		case "POST":
			// Создание товара
			var req struct {
				Name         string  `json:"name"`
				Slug         string  `json:"slug"`
				Description  string  `json:"description"`
				Price        float64 `json:"price"`
				CategoryID   int     `json:"category_id"`
				Stock        int     `json:"stock"`
				MainImageURL string  `json:"main_image_url"`
				IsActive     bool    `json:"is_active"`
			}

			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				sendJSONError(w, http.StatusBadRequest, "Неверный формат данных")
				return
			}

			// Проверка обязательных полей
			if req.Name == "" || req.Slug == "" || req.Price <= 0 || req.CategoryID == 0 {
				sendJSONError(w, http.StatusBadRequest, "Заполните все обязательные поля")
				return
			}

			// Создаем товар
			productData := &models.CreateProductRequest{
				Name:         req.Name,
				Slug:         req.Slug,
				Description:  req.Description,
				Price:        req.Price,
				CategoryID:   req.CategoryID,
				Stock:        req.Stock,
				MainImageURL: req.MainImageURL,
			}

			id, err := productRepo.CreateProduct(productData)
			if err != nil {
				sendJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Товар успешно создан",
				"id":      id,
			})
		}
	}).Methods("GET", "POST")

	// Обновление товара
	r.HandleFunc("/api/admin/products/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		vars := mux.Vars(r)
		idStr := vars["id"]

		id, err := strconv.Atoi(idStr)
		if err != nil {
			sendJSONError(w, http.StatusBadRequest, "Неверный ID товара")
			return
		}

		switch r.Method {
		case "PUT":
			var req struct {
				Name         string  `json:"name"`
				Description  string  `json:"description"`
				Price        float64 `json:"price"`
				Stock        int     `json:"stock"`
				MainImageURL string  `json:"main_image_url"`
				IsActive     *bool   `json:"is_active"`
			}

			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				sendJSONError(w, http.StatusBadRequest, "Неверный формат данных")
				return
			}

			// Обновляем товар
			productData := &models.UpdateProductRequest{
				Name:         req.Name,
				Description:  req.Description,
				Price:        req.Price,
				Stock:        req.Stock,
				MainImageURL: req.MainImageURL,
				IsActive:     req.IsActive,
			}

			err = productRepo.UpdateProduct(id, productData)
			if err != nil {
				sendJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}

			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Товар успешно обновлен",
			})

		case "DELETE":
			log.Printf("🗑️ DELETE запрос на удаление товара #%d", id)

			err := productRepo.DeleteProduct(id)
			if err != nil {
				log.Printf("❌ Ошибка удаления товара #%d: %v", id, err)
				sendJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}

			log.Printf("Товар #%d успешно удален", id)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Товар успешно удален",
			})
		}
	}).Methods("PUT", "DELETE")

	// Категории API
	r.HandleFunc("/api/admin/categories", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Получаем реальные категории из БД
		db := database.GetDB()
		rows, err := db.Query(`
			SELECT c.id, c.name, c.slug, c.description,
				   COUNT(p.id) as products_count
			FROM categories c
			LEFT JOIN products p ON c.id = p.category_id
			GROUP BY c.id, c.name, c.slug, c.description
			ORDER BY c.name
		`)

		if err != nil {
			// Если ошибка, возвращаем пустой массив
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success":    true,
				"categories": []interface{}{},
			})
			return
		}
		defer rows.Close()

		var categories []map[string]interface{}
		for rows.Next() {
			var id, productsCount int
			var name, slug, description string

			err := rows.Scan(&id, &name, &slug, &description, &productsCount)
			if err != nil {
				continue
			}

			categories = append(categories, map[string]interface{}{
				"id":             id,
				"name":           name,
				"slug":           slug,
				"description":    description,
				"products_count": productsCount,
			})
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":    true,
			"categories": categories,
		})
	}).Methods("GET")

	// ПОЛЬЗОВАТЕЛИ API
	r.HandleFunc("/api/admin/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.Method {
		case "GET":
			// Логируем для отладки
			log.Printf("GET /api/admin/users - получение списка пользователей")

			// Получаем реальных пользователей из БД
			db := database.GetDB()
			rows, err := db.Query(`
            SELECT id, email, first_name, last_name, phone, role,
                   created_at, updated_at
            FROM users
            ORDER BY created_at DESC
        `)

			if err != nil {
				log.Printf("❌ Ошибка SQL запроса: %v", err)
				sendJSONError(w, http.StatusInternalServerError, "Не удалось загрузить пользователей")
				return
			}
			defer rows.Close()

			var users []map[string]interface{}
			for rows.Next() {
				var id int
				var email, firstName, lastName, phone, role string
				var createdAt, updatedAt time.Time

				err := rows.Scan(&id, &email, &firstName, &lastName, &phone, &role, &createdAt, &updatedAt)
				if err != nil {
					log.Printf("Ошибка сканирования строки: %v", err)
					continue
				}

				users = append(users, map[string]interface{}{
					"id":         id,
					"email":      email,
					"first_name": firstName,
					"last_name":  lastName,
					"phone":      phone,
					"role":       role,
					"created_at": createdAt.Format("2006-01-02 15:04:05"),
				})
			}

			if err = rows.Err(); err != nil {
				log.Printf("❌ Ошибка при обработке результатов: %v", err)
			}

			log.Printf("Найдено пользователей: %d", len(users))
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"users":   users,
			})

		case "POST":
			// Создание пользователя
			// Логируем тело запроса для отладки
			bodyBytes, _ := io.ReadAll(r.Body)
			log.Printf("Тело запроса: %s", string(bodyBytes))

			// Восстанавливаем тело запроса для парсинга
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			var req struct {
				Email     string `json:"email"`
				Password  string `json:"password"`
				FirstName string `json:"first_name"`
				LastName  string `json:"last_name"`
				Phone     string `json:"phone"`
				Role      string `json:"role"`
			}

			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				log.Printf("❌ Ошибка декодирования JSON: %v", err)
				sendJSONError(w, http.StatusBadRequest, "Неверный формат JSON")
				return
			}

			// Простая валидация
			if req.Email == "" || req.Password == "" {
				sendJSONError(w, http.StatusBadRequest, "Email и пароль обязательны")
				return
			}

			log.Printf("Создание пользователя: Email=%s, Name=%s %s",
				req.Email, req.FirstName, req.LastName)

			// Создаем пользователя через репозиторий
			userData := &models.CreateUserRequest{
				Email:     req.Email,
				Password:  req.Password,
				FirstName: req.FirstName,
				LastName:  req.LastName,
				Phone:     req.Phone,
			}

			id, err := userRepo.CreateUser(userData)
			if err != nil {
				log.Printf("❌ Ошибка создания пользователя в БД: %v", err)
				sendJSONError(w, http.StatusInternalServerError, "Ошибка создания пользователя: "+err.Error())
				return
			}

			// Если указана роль admin, обновляем
			if req.Role == "admin" {
				db := database.GetDB()
				_, err = db.Exec("UPDATE users SET role = 'admin' WHERE id = $1", id)
				if err != nil {
					log.Printf("Не удалось установить роль admin: %v", err)
				}
			}

			log.Printf("Пользователь создан с ID: %d", id)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Пользователь успешно создан",
				"id":      id,
			})
		}
	}).Methods("GET", "POST")

	// Обновление и удаление пользователя
	r.HandleFunc("/api/admin/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		vars := mux.Vars(r)
		idStr := vars["id"]
		id, err := strconv.Atoi(idStr)

		if err != nil {
			sendJSONError(w, http.StatusBadRequest, "Неверный ID пользователя")
			return
		}

		switch r.Method {
		case "PUT":
			var req struct {
				Email     string `json:"email"`
				FirstName string `json:"first_name"`
				LastName  string `json:"last_name"`
				Phone     string `json:"phone"`
				Role      string `json:"role"`
			}

			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				sendJSONError(w, http.StatusBadRequest, "Неверный формат данных")
				return
			}

			db := database.GetDB()

			// Обновляем пользователя
			_, err = db.Exec(`
				UPDATE users
				SET email = COALESCE(NULLIF($1, ''), email),
					first_name = COALESCE(NULLIF($2, ''), first_name),
					last_name = COALESCE(NULLIF($3, ''), last_name),
					phone = COALESCE(NULLIF($4, ''), phone),
					role = COALESCE(NULLIF($5, ''), role),
					updated_at = CURRENT_TIMESTAMP
				WHERE id = $6
			`, req.Email, req.FirstName, req.LastName, req.Phone, req.Role, id)

			if err != nil {
				sendJSONError(w, http.StatusInternalServerError, "Не удалось обновить пользователя: "+err.Error())
				return
			}

			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Пользователь #" + idStr + " обновлен",
			})

		case "DELETE":
			log.Printf("DELETE запрос на удаление пользователя #%d", id)

			// Проверяем, не пытаемся ли удалить последнего админа
			db := database.GetDB()

			var adminCount int
			err := db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin' AND id != $1", id).Scan(&adminCount)
			if err != nil {
				sendJSONError(w, http.StatusInternalServerError, "Ошибка проверки администраторов: "+err.Error())
				return
			}

			if adminCount == 0 {
				sendJSONError(w, http.StatusBadRequest, "Нельзя удалить последнего администратора")
				return
			}

			_, err = db.Exec("DELETE FROM users WHERE id = $1", id)
			if err != nil {
				sendJSONError(w, http.StatusInternalServerError, "Не удалось удалить пользователя: "+err.Error())
				return
			}

			log.Printf("Пользователь #%d успешно удален", id)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Пользователь #" + idStr + " удален",
			})
		}
	}).Methods("PUT", "DELETE")

	// Загрузка изображений (рабочая версия)
	r.HandleFunc("/api/admin/upload-image", func(w http.ResponseWriter, r *http.Request) {
		// Парсим multipart форму
		err := r.ParseMultipartForm(10 << 20) // 10 MB
		if err != nil {
			sendJSONError(w, http.StatusBadRequest, "Не удалось разобрать форму")
			return
		}

		// Получаем файл
		file, handler, err := r.FormFile("image")
		if err != nil {
			sendJSONError(w, http.StatusBadRequest, "Не удалось получить файл")
			return
		}
		defer file.Close()

		// Создаем уникальное имя файла
		filename := "upload_" + strconv.FormatInt(time.Now().UnixNano(), 10) + "_" + handler.Filename

		// Создаем директорию если не существует
		uploadDir := "./static/uploads"
		os.MkdirAll(uploadDir, 0755)

		// Сохраняем файл
		filePath := filepath.Join(uploadDir, filename)
		dst, err := os.Create(filePath)
		if err != nil {
			sendJSONError(w, http.StatusInternalServerError, "Не удалось сохранить файл")
			return
		}
		defer dst.Close()

		_, err = io.Copy(dst, file)
		if err != nil {
			sendJSONError(w, http.StatusInternalServerError, "Ошибка при сохранении файла")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   true,
			"message":   "Изображение загружено",
			"image_url": "/static/uploads/" + filename,
		})
	}).Methods("POST")

	// Запуск сервера
	port := ":8080"
	log.Printf("Сервер запущен на http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, r))
}

// Вспомогательная функция для статических страниц
func serveStaticPage(title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		html := fmt.Sprintf(`
			<!DOCTYPE html>
			<html>
			<head>
				<title>%s - Смешарики</title>
				<style>
					body { font-family: Arial, sans-serif; text-align: center; padding: 50px; }
					h1 { color: #ff6b6b; }
					a { color: #4ecdc4; text-decoration: none; font-weight: bold; }
				</style>
			</head>
			<body>
				<h1>%s</h1>
				<p>Страница в разработке</p>
				<a href="/">На главную</a> |
				<a href="/admin">В админку</a>
			</body>
			</html>
		`, title, title)
		w.Write([]byte(html))
	}
}
