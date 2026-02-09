package usecase

import (
	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/repository"
)

type ProductUsecase struct {
	productRepo *repository.ProductRepository
	userRepo    *repository.UserRepository
}

func NewProductUsecase(pRepo *repository.ProductRepository, uRepo *repository.UserRepository) *ProductUsecase {
	return &ProductUsecase{pRepo, uRepo}
}

func (u *ProductUsecase) CreateProduct(userID uint, input entity.Product) error {
	toko, err := u.userRepo.FindTokoByUserID(userID)
	if err != nil {
		return err
	}
	input.TokoID = toko.ID
	return u.productRepo.Create(&input)
}

// UPDATE: Tambah logika Pagination
// Return tambah 1 variable: total data (int64)
func (u *ProductUsecase) GetAllProducts(tokoID uint, name string, page, limit int) ([]entity.Product, int64, error) {
	// Default Value
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}

	// Rumus Offset: (Halaman - 1) * Jumlah per halaman
	offset := (page - 1) * limit

	return u.productRepo.FindAll(tokoID, name, limit, offset)
}
