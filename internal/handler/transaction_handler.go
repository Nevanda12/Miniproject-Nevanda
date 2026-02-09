package handler

import (
	"encoding/json"
	"go-ecommerce/internal/middleware"
	"go-ecommerce/internal/repository"
	"net/http"
)

type TransactionHandler struct {
	repo *repository.TransactionRepository
}

func NewTransactionHandler(repo *repository.TransactionRepository) *TransactionHandler {
	return &TransactionHandler{repo}
}

// Input JSON dari Postman
type CreateTransactionRequest struct {
	AddressID uint                      `json:"address_id"`
	Items     []repository.CheckoutItem `json:"items"`
}

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Ambil UserID dari Token
	userID := r.Context().Value(middleware.ContextUserID).(float64)

	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Input", http.StatusBadRequest)
		return
	}

	// Panggil Repository Langsung
	err := h.repo.CreateTransaction(uint(userID), req.AddressID, req.Items)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Transaksi Berhasil!"})
}
