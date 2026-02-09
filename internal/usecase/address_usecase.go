package usecase

import (
	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/repository"
)

type AddressUsecase struct {
	repo *repository.AddressRepository
}

func NewAddressUsecase(repo *repository.AddressRepository) *AddressUsecase {
	return &AddressUsecase{repo}
}

func (u *AddressUsecase) CreateAddress(userID uint, req entity.Address) error {
	req.UserID = userID
	return u.repo.Create(&req)
}

func (u *AddressUsecase) GetProvinces() ([]entity.ProvinceAPI, error) {
	return u.repo.FetchProvinces()
}

func (u *AddressUsecase) GetCities(provinceID string) ([]entity.CityAPI, error) {
	return u.repo.FetchCities(provinceID)
}
