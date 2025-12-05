package handlers

import (
	"fmt"
	"net/http"
	"online-store/internal/database"
)

func CategoriesHandler(w http.ResponseWriter, r *http.Request) {
	db := database.GetDB()
	rows, err := db.Query("SELECT id, name, slug, description FROM categories ORDER BY id")
	if err != nil {
		http.Error(w, `{"error": "Не удалось получить категории"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var result string = "{\"categories\":["
	first := true

	for rows.Next() {
		var id int
		var name, slug, description string
		err := rows.Scan(&id, &name, &slug, &description)
		if err != nil {
			continue
		}

		if !first {
			result += ","
		}
		first = false

		result += fmt.Sprintf(`{"id":%d,"name":"%s","slug":"%s","description":"%s"}`,
			id, name, slug, description)
	}

	result += "]}"

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(result))
}
