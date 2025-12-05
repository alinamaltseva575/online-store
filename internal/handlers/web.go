package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
)

var templates *template.Template

// InitTemplates инициализирует HTML шаблоны
func InitTemplates() error {
	// Создаем новый набор шаблонов
	tmpl := template.New("").Funcs(template.FuncMap{})

	// Загружаем все шаблоны
	layouts, err := filepath.Glob("templates/*.html")
	if err != nil {
		return err
	}

	partials, err := filepath.Glob("templates/partials/*.html")
	if err != nil {
		return err
	}

	// Объединяем все файлы
	var files []string
	files = append(files, layouts...)
	files = append(files, partials...)

	// Парсим все шаблоны
	templates, err = tmpl.ParseFiles(files...)
	if err != nil {
		return err
	}

	return nil
}

// renderTemplate рендерит HTML шаблон
func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	err := templates.ExecuteTemplate(w, tmpl, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// WebHomeHandler - новая версия HomeHandler с шаблонами
func WebHomeHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "Магазин Смешариков - Главная",
		"User": map[string]interface{}{
			"IsAdmin":   false,
			"FirstName": "Гость",
		},
	}
	renderTemplate(w, "home.html", data)
}
