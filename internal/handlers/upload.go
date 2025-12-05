package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// UploadImageHandler обработчик загрузки изображений
func UploadImageHandler(w http.ResponseWriter, r *http.Request) {
	// Максимальный размер файла 10MB
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, `{"error": "Файл слишком большой (макс. 10MB)"}`, http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("image")
	if err != nil {
		http.Error(w, `{"error": "Не удалось получить файл"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Проверяем тип файла
	buff := make([]byte, 512)
	_, err = file.Read(buff)
	if err != nil {
		http.Error(w, `{"error": "Не удалось прочитать файл"}`, http.StatusBadRequest)
		return
	}

	filetype := http.DetectContentType(buff)
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}

	if !allowedTypes[filetype] {
		http.Error(w, `{"error": "Разрешены только JPEG, PNG, GIF и WebP"}`, http.StatusBadRequest)
		return
	}

	// Возвращаемся к началу файла
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		http.Error(w, `{"error": "Ошибка чтения файла"}`, http.StatusBadRequest)
		return
	}

	// Создаем уникальное имя файла
	ext := filepath.Ext(handler.Filename)
	filename := time.Now().Format("20060102150405") + ext

	// Создаем директорию если не существует
	uploadDir := "./static/uploads"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, 0755)
	}

	// Сохраняем файл
	filePath := filepath.Join(uploadDir, filename)
	f, err := os.Create(filePath)
	if err != nil {
		http.Error(w, `{"error": "Не удалось сохранить файл: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	defer f.Close()

	_, err = io.Copy(f, file)
	if err != nil {
		http.Error(w, `{"error": "Ошибка при сохранении файла: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	// Возвращаем URL
	imageURL := "/static/uploads/" + filename

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"message":   "Изображение загружено",
		"image_url": imageURL,
	})
}
