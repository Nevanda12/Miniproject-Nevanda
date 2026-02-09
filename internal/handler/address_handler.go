package handler

import (
	"encoding/json"
	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/middleware"
	"go-ecommerce/internal/usecase"
	"net/http"

	"github.com/gorilla/mux"
)

type AddressHandler struct {
	usecase *usecase.AddressUsecase
}

func NewAddressHandler(u *usecase.AddressUsecase) *AddressHandler {
	return &AddressHandler{u}
}

// 1. Tambah Alamat
func (h *AddressHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextUserID).(float64)

	var req entity.Address
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if err := h.usecase.CreateAddress(uint(userID), req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Alamat berhasil disimpan"})
}

// 2. Get Provinsi (Public / Protected)
func (h *AddressHandler) GetProvinces(w http.ResponseWriter, r *http.Request) {
	provinces, err := h.usecase.GetProvinces()
	if err != nil {
		http.Error(w, "Gagal mengambil data provinsi", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(provinces)
}

// 3. Get Kota by Province ID
func (h *AddressHandler) GetCities(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	provID := vars["id"]

	cities, err := h.usecase.GetCities(provID)
	if err != nil {
		http.Error(w, "Gagal mengambil data kota", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cities)
}
