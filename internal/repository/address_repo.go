package repository

import (
	"encoding/json"
	"go-ecommerce/internal/entity"
	"net/http"

	"gorm.io/gorm"
)

type AddressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) *AddressRepository {
	return &AddressRepository{db}
}

// 1. Simpan Alamat ke Database
func (r *AddressRepository) Create(addr *entity.Address) error {
	return r.db.Create(addr).Error
}

// 2. Ambil Daftar Provinsi dari API Eksternal (emsifa.com)
func (r *AddressRepository) FetchProvinces() ([]entity.ProvinceAPI, error) {
	// Tembak URL API
	resp, err := http.Get("https://www.emsifa.com/api-wilayah-indonesia/api/provinces.json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Decode JSON hasilnya ke struct
	var provinces []entity.ProvinceAPI
	if err := json.NewDecoder(resp.Body).Decode(&provinces); err != nil {
		return nil, err
	}

	return provinces, nil
}

// 3. Ambil Daftar Kota berdasarkan ID Provinsi
func (r *AddressRepository) FetchCities(provinceID string) ([]entity.CityAPI, error) {
	url := "https://www.emsifa.com/api-wilayah-indonesia/api/regencies/" + provinceID + ".json"

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var cities []entity.CityAPI
	if err := json.NewDecoder(resp.Body).Decode(&cities); err != nil {
		return nil, err
	}

	return cities, nil
}
