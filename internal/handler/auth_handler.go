package handler

import (
	"encoding/json"
	"net/http"

	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/middleware" // <-- [FIX 1] Tambah Import ini
	"go-ecommerce/internal/usecase"
)

type AuthHandler struct {
	authUsecase *usecase.AuthUsecase // Perhatikan huruf 'a' kecil di depan
}

func NewAuthHandler(authUsecase *usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{authUsecase}
}

// REGISTER
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var user entity.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// [FIX 2] Pakai huruf 'a' kecil (h.authUsecase)
	if err := h.authUsecase.Register(user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Register berhasil, Toko dibuat!"})
}

// LOGIN
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	token, err := h.authUsecase.Login(input.Email, input.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Login berhasil",
		"token":   token,
	})
}

// UPDATE PROFILE (YANG BARU)
func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextUserID).(float64)

	var input struct {
		Name string `json:"name"`
		NoHP string `json:"no_hp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// [FIX 2] Pakai huruf 'a' kecil
	if err := h.authUsecase.UpdateProfile(uint(userID), input.Name, input.NoHP); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Profil berhasil diupdate"})
}
