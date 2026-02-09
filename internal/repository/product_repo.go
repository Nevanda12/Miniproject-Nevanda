package repository

import (
	"go-ecommerce/internal/entity"
	"strings"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db}
}

func (r *ProductRepository) Create(product *entity.Product) error {
	return r.db.Create(product).Error
}

// UPDATE: Tambah parameter 'name' untuk filtering
func (r *ProductRepository) FindAll(tokoID uint, name string, limit int, offset int) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	// 1. Mulai Query
	query := r.db.Model(&entity.Product{})

	// 2. Filter by TokoID (Kalau ada)
	if tokoID != 0 {
		query = query.Where("toko_id = ?", tokoID)
	}

	// 3. Filter by Name (LIKE %name%)
	if name != "" {
		// Pakai LOWER biar tidak case-sensitive (Laptop = laptop)
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(name)+"%")
	}

	// 4. Hitung Total Data (Sebelum dipotong limit) untuk info pagination
	query.Count(&total)

	// 5. Eksekusi dengan Pagination
	err := query.Limit(limit).Offset(offset).Find(&products).Error

	return products, total, err
}
