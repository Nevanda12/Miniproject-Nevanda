package handler

import (
	"encoding/json"
	"go-ecommerce/internal/middleware" // Import middleware buat akses key context
	"go-ecommerce/internal/usecase"
	"net/http"
)

type CategoryHandler struct {
	usecase *usecase.CategoryUsecase
}

func NewCategoryHandler(usecase *usecase.CategoryUsecase) *CategoryHandler {
	return &CategoryHandler{usecase}
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil Role dari Context
	role := r.Context().Value(middleware.ContextRole).(string)

	var input struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// 2. Kirim ke Usecase
	if err := h.usecase.CreateCategory(role, input.Name); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden) // 403 Forbidden
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Kategori berhasil dibuat"})
}

func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	categories, err := h.usecase.GetAllCategories()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}
