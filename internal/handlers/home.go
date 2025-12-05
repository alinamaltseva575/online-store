package handlers

import (
	"net/http"
)

// HomeHandler - обработчик главной страницы
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Если есть InitTemplates и renderTemplate - используем их
	if templates != nil {
		data := map[string]interface{}{
			"Title": "Магазин Смешариков - Главная",
			"User":  nil, // TODO: Добавить пользователя из сессии
		}
		renderTemplate(w, "home.html", data)
		return
	}

	// Если шаблоны еще не инициализированы, используем старый вариант
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := `
    <!DOCTYPE html>
    <html>
    <head>
        <title>Магазин Смешариков</title>
        <link rel="stylesheet" href="/static/css/style.css">
        <link rel="stylesheet" href="/static/css/home.css">
        <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
        <link href="https://fonts.googleapis.com/css2?family=Comic+Neue:wght@400;700&family=Nunito:wght@400;600;700&display=swap" rel="stylesheet">
        <style>
            body { font-family: Arial, sans-serif; text-align: center; padding: 50px; }
            h1 { color: #ff6b6b; }
            .logo { font-size: 48px; }
            .api-link { margin: 10px; display: inline-block; }
        </style>
    </head>
    <body>
        <div class="logo">🎁</div>
        <h1>Добро пожаловать в магазин Смешариков!</h1>
        <p>Здесь вы найдете лучший мерч с любимыми персонажами</p>

        <div class="api-link">
            <a href="/api/categories">📁 Категории</a>
        </div>
        <div class="api-link">
            <a href="/api/products">🛍️ Товары</a>
        </div>
        <div class="api-link">
            <a href="/health">❤️‍🩹 Здоровье сервера</a>
        </div>
    </body>
    </html>`
	w.Write([]byte(html))
}

// HealthHandler - проверка здоровья сервера
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status": "ok", "message": "Сервер работает!", "service": "Smeshariki Store"}`))
}
