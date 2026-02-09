package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv" // <-- Penting buat Pagination
	"time"

	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/middleware"
	"go-ecommerce/internal/usecase"
)

type ProductHandler struct {
	usecase *usecase.ProductUsecase
}

func NewProductHandler(u *usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{u}
}

// 1. Create Product (Upload File)
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Parse Multipart (Max 10MB)
	r.ParseMultipartForm(10 << 20)

	// Ambil data Text
	name := r.FormValue("name")
	price, _ := strconv.Atoi(r.FormValue("price"))
	stock, _ := strconv.Atoi(r.FormValue("stock"))
	desc := r.FormValue("description")
	catID, _ := strconv.Atoi(r.FormValue("category_id"))

	// Ambil data File
	file, handler, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "Foto wajib diupload", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Simpan File
	filename := fmt.Sprintf("%d-%s", time.Now().Unix(), handler.Filename)
	path := filepath.Join("uploads", filename)

	os.MkdirAll("uploads", os.ModePerm)
	dst, err := os.Create(path)
	if err != nil {
		http.Error(w, "Gagal simpan file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	// Context User
	userID := r.Context().Value(middleware.ContextUserID).(float64)

	product := entity.Product{
		Name:        name,
		Price:       price,
		Stock:       stock,
		Description: desc,
		CategoryID:  uint(catID),
		PhotoURL:    path,
	}

	if err := h.usecase.CreateProduct(uint(userID), product); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Produk berhasil diupload!"})
}

// 2. Get All Products (Pagination & Filter)
// INI BAGIAN YANG TADI ERROR
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// Ambil Query Params
	query := r.URL.Query()
	name := query.Get("name")

	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("limit"))

	// Panggil Usecase
	products, total, err := h.usecase.GetAllProducts(0, name, page, limit)
	if err != nil {
		http.Error(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}

	// Bungkus Response
	response := map[string]interface{}{
		"data": products,
		"meta": map[string]interface{}{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
