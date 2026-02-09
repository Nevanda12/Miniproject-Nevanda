package entity

import "time"

// Data Alamat yang disimpan di DB kita
type Address struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `json:"user_id"`
	JudulAlamat  string    `json:"judul_alamat"`
	Penerima     string    `json:"penerima"`
	NoHP         string    `json:"no_hp"`
	KotaID       string    `json:"kota_id"`
	ProvinsiID   string    `json:"provinsi_id"`
	DetailAlamat string    `json:"detail_alamat"`
	CreatedAt    time.Time `json:"created_at"`
}

// Struct untuk menampung respon dari API emsifa.com
type ProvinceAPI struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CityAPI struct {
	ID         string `json:"id"`
	ProvinceID string `json:"province_id"`
	Name       string `json:"name"`
}
