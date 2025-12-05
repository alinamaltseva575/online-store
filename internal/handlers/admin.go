package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"online-store/internal/models"
	"online-store/internal/repository"
	"github.com/gorilla/mux"
)

var productRepo *repository.ProductRepository
var categoryRepo *repository.CategoryRepository

func InitAdminRepositories(pRepo *repository.ProductRepository, cRepo *repository.CategoryRepository) {
	productRepo = pRepo
	categoryRepo = cRepo
}

// AdminProductsHandler - получение всех товаров для админки
func AdminProductsHandler(w http.ResponseWriter, r *http.Request) {
	products, err := productRepo.GetAllProducts()
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"products": products,
	})
}

// AdminCreateProductHandler - создание товара
func AdminCreateProductHandler(w http.ResponseWriter, r *http.Request) {
	var product models.CreateProductRequest
	err := json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		http.Error(w, `{"error": "Неверный формат данных"}`, http.StatusBadRequest)
		return
	}

	// Валидация
	if product.Name == "" || product.Price <= 0 || product.CategoryID == 0 {
		http.Error(w, `{"error": "Заполните все обязательные поля"}`, http.StatusBadRequest)
		return
	}

	id, err := productRepo.CreateProduct(&product)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Товар успешно создан",
		"id":      id,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// AdminUpdateProductHandler - обновление товара
func AdminUpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "Неверный ID товара"}`, http.StatusBadRequest)
		return
	}

	var product models.UpdateProductRequest
	err = json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		http.Error(w, `{"error": "Неверный формат данных"}`, http.StatusBadRequest)
		return
	}

	err = productRepo.UpdateProduct(id, &product)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Товар успешно обновлен",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// AdminDeleteProductHandler - удаление товара
func AdminDeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "Неверный ID товара"}`, http.StatusBadRequest)
		return
	}

	err = productRepo.DeleteProduct(id)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Товар успешно удален",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// AdminCategoriesHandler - получение всех категорий
func AdminCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать получение категорий
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"categories": []interface{}{},
	})
}
