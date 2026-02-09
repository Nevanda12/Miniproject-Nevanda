package usecase

import (
	"errors"
	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/repository"
)

type CategoryUsecase struct {
	repo *repository.CategoryRepository
}

func NewCategoryUsecase(repo *repository.CategoryRepository) *CategoryUsecase {
	return &CategoryUsecase{repo}
}

// butuh parameter role di sini
func (u *CategoryUsecase) CreateCategory(role string, name string) error {
	if role != "admin" {
		return errors.New("kamu bukan admin! Dilarang masuk")
	}

	category := entity.Category{Name: name}
	return u.repo.Create(&category)
}

func (u *CategoryUsecase) GetAllCategories() ([]entity.Category, error) {
	return u.repo.GetAll()
}
