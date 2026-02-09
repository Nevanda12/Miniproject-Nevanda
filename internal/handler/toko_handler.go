package handler

import (
	"encoding/json"
	"go-ecommerce/internal/middleware"
	"go-ecommerce/internal/usecase"
	"net/http"
)

type TokoHandler struct {
	usecase *usecase.TokoUsecase
}

func NewTokoHandler(u *usecase.TokoUsecase) *TokoHandler {
	return &TokoHandler{u}
}

func (h *TokoHandler) GetMyToko(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextUserID).(float64)

	toko, err := h.usecase.GetMyToko(uint(userID))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(toko)
}

func (h *TokoHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextUserID).(float64)

	var input struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if err := h.usecase.UpdateToko(uint(userID), input.Name, input.Url); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Toko berhasil diupdate"})
}
