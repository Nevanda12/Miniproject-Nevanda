package usecase

import (
	"errors"
	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/repository"
)

type TokoUsecase struct {
	repo *repository.UserRepository // Kita pakai UserRepo karena Toko nempel disana
}

func NewTokoUsecase(repo *repository.UserRepository) *TokoUsecase {
	return &TokoUsecase{repo}
}

func (u *TokoUsecase) UpdateToko(userID uint, name, url string) error {
	// 1. Cari Toko milik User ini
	toko, err := u.repo.FindTokoByUserID(userID)
	if err != nil {
		return errors.New("toko tidak ditemukan")
	}

	// 2. Update Data
	if name != "" {
		toko.Name = name
	}
	if url != "" {
		toko.Url = url
	}

	// 3. Simpan
	return u.repo.UpdateToko(toko)
}

func (u *TokoUsecase) GetMyToko(userID uint) (*entity.Toko, error) {
	return u.repo.FindTokoByUserID(userID)
}
